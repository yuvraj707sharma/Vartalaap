package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

const sarvamBaseURL = "https://api.sarvam.ai"

type Message struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type WordHint struct {
	Phrase  string `json:"phrase"`
	Meaning string `json:"meaning"`
}

type TurnRequest struct {
	SceneID      string    `json:"sceneId"`
	History      []Message `json:"history"`
	UserText     string    `json:"userText"`
	HesitationMs int       `json:"hesitationMs"`
	Step         int       `json:"step"`
}

type TurnResponse struct {
	Mode             string     `json:"mode"` // "npc" or "tutor"
	NpcReply         string     `json:"npcReply,omitempty"`
	TutorHindi       string     `json:"tutorHindi,omitempty"`
	SuggestedEnglish string     `json:"suggestedEnglish,omitempty"`
	WordByWord       []WordHint `json:"wordByWord,omitempty"`
	NextStep         int        `json:"nextStep"`
	Completed        bool       `json:"completed"`
	Engine           string     `json:"engine"` // "sarvam" or "local"
}

type TTSRequest struct {
	Text         string `json:"text"`
	Role         string `json:"role"` // "npc" or "tutor"
	LanguageCode string `json:"languageCode"`
}

var httpClient = &http.Client{Timeout: 25 * time.Second}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func sarvamKey() string {
	return strings.TrimSpace(os.Getenv("SARVAM_API_KEY"))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "ok",
		"sarvamConfigured": sarvamKey() != "",
	})
}

func handleSTT(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	key := sarvamKey()
	if key == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"transcript":   "",
			"useWebSpeech": true,
			"engine":       "local",
		})
		return
	}

	if err := r.ParseMultipartForm(15 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart audio"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "audio file missing"})
		return
	}
	defer file.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", header.Filename)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := io.Copy(part, file); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = writer.WriteField("model", "saaras:v4")
	_ = writer.WriteField("mode", "codemix")
	_ = writer.Close()

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/speech-to-text", &body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		writeJSON(w, resp.StatusCode, map[string]string{"error": string(raw)})
		return
	}

	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	writeJSON(w, http.StatusOK, map[string]any{
		"transcript":   parsed["transcript"],
		"languageCode": parsed["language_code"],
		"engine":       "sarvam",
	})
}

func checkPrismFluency(key, sceneID, userText string, hesitationMs int) (bool, string) {
	payload := map[string]any{
		"model": "sarvam-prism",
		"state": fmt.Sprintf(
			"Scene: %s. HesitationMs: %d. Learner said: %q",
			sceneID, hesitationMs, userText,
		),
		"questions": map[string]any{
			"needs_coach": map[string]any{
				"type":         "noul",
				"instructions": "Did the learner switch to Hindi/Hinglish, freeze/stutter, or fail to form a clear English reply?",
			},
			"quality": map[string]any{
				"type":         "choice",
				"instructions": "Classify the spoken English attempt.",
				"options":      []string{"fluent", "hinglish", "stutter", "unclear"},
			},
		},
	}

	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/v2/systemone", bytes.NewReader(b))
	if err != nil {
		return false, ""
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil || resp.StatusCode >= 300 {
		if resp != nil {
			resp.Body.Close()
		}
		return false, ""
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return false, ""
	}

	needsCoach := false
	quality := ""
	if answers, ok := out["answers"].(map[string]any); ok {
		if nc, ok := answers["needs_coach"].(map[string]any); ok {
			if ans, ok := nc["answer"].(bool); ok {
				needsCoach = ans
			}
		}
		if q, ok := answers["quality"].(map[string]any); ok {
			if ans, ok := q["answer"].(string); ok {
				quality = ans
			}
		}
	}
	return needsCoach, quality
}

func callSarvamTurn(key string, reqData TurnRequest) (*TurnResponse, error) {
	needsCoach, prismQuality := checkPrismFluency(key, reqData.SceneID, reqData.UserText, reqData.HesitationMs)

	sceneDesc := "You are a friendly barista at a neighborhood cafe in Jaipur. Goal: help the user order a coffee/chai in 2 simple English turns (1: take drink & customization, 2: confirm & wrap up politely)."
	if reqData.SceneID == "office" {
		sceneDesc = "You are a friendly technical interviewer at an IT office in Jaipur. Goal: conduct a 2-turn mock job interview in clear English (1: ask candidate to introduce themselves and explain their project, 2: ask one quick follow-up about their role or challenge and wrap up encouragingly)."
	} else if reqData.SceneID == "park" {
		sceneDesc = "You are a friendly local sitting on a bench at Jaipur City Park. Goal: help the user ask for directions politely in 2 simple English turns (1: give clear landmark directions, 2: confirm they understood and wish them well)."
	} else if reqData.SceneID == "taxi" {
		sceneDesc = "You are a friendly taxi driver at a local taxi stand. Goal: help the user book a ride in 2 simple English turns (1: ask destination/confirm route, 2: confirm fare and start ride politely)."
	}

	systemPrompt := fmt.Sprintf(`%s
Current scene step: %d (complete after step >= 1 when the user clearly completes their order or confirms their ride).
Prism signal: needs_coach=%v, quality=%q, hesitationMs=%d.

Respond ONLY with valid JSON matching this schema:
{
  "mode": "npc" or "tutor",
  "npcReply": "short natural Indian English reply from the cafe barista or taxi driver (when mode=npc)",
  "tutorHindi": "warm reassuring Hindi/Hinglish coaching like 'Sunn, ghabra mat! Isko English me aise bolenge...' (when mode=tutor)",
  "suggestedEnglish": "clean natural English sentence the learner can repeat (when mode=tutor)",
  "wordByWord": [{"phrase": "English chunk", "meaning": "Hindi meaning"}],
  "nextStep": integer,
  "completed": boolean
}
Rules:
- If the learner spoke Hinglish/Hindi, froze, used fillers like 'uh/umm', or needs_coach=true, set mode="tutor" and keep nextStep=%d, completed=false.
- If the learner spoke understandable English on topic, set mode="npc", advance nextStep to %d, and set completed=true once they have answered the main request and follow-up (step >= 1).`,
		sceneDesc, reqData.Step, needsCoach, prismQuality, reqData.HesitationMs, reqData.Step, reqData.Step+1)

	msgs := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}
	for _, h := range reqData.History {
		role := "user"
		if h.Role == "npc" {
			role = "assistant"
		}
		msgs = append(msgs, map[string]string{"role": role, "content": h.Text})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": reqData.UserText})

	chatBody, _ := json.Marshal(map[string]any{
		"model":       "sarvam-105b-conversations",
		"messages":    msgs,
		"temperature": 0.4,
		"max_tokens":  450,
	})

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/v2/chat/completions", bytes.NewReader(chatBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("sarvam chat error %d: %s", resp.StatusCode, string(raw))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &chatResp); err != nil || len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("empty sarvam chat response")
	}

	content := strings.TrimSpace(chatResp.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var out TurnResponse
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, err
	}
	out.Engine = "sarvam"
	return &out, nil
}

func containsAny(text string, words []string) bool {
	lower := strings.ToLower(text)
	for _, w := range words {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

func localFallbackTurn(reqData TurnRequest) TurnResponse {
	text := strings.TrimSpace(reqData.UserText)
	lower := strings.ToLower(text)

	hinglishTriggers := []string{
		"bhai", "bhaiya", "ek ", "dena", "chahiye", "mujhe", "kitna", "paisa",
		"rupay", "jana", "jaana", "cheeni", "kam ", "meetha", "kar do", "kardo",
		"batao", "help", "madad", "kaise", "kya bolu", "hindi", "samajh", "uh", "umm",
		"kidhar", "kaha", "kahan", "rasta", "raasta", "mera naam", "maine", "banaya", "kaam", "matlab",
	}

	needsHelp := text == "" || len(strings.Fields(text)) <= 1 || reqData.HesitationMs > 2600 || containsAny(lower, hinglishTriggers)

	if reqData.SceneID == "office" {
		if needsHelp {
			if reqData.Step == 0 {
				return TurnResponse{
					Mode:             "tutor",
					TutorHindi:       "Ghabra mat! Interviewer ke saamne apna introduction aur project confidence se aise bolo:",
					SuggestedEnglish: "Hi, I am a computer science student, and I built an AI speaking app to help learners practice English.",
					WordByWord: []WordHint{
						{Phrase: "I am a ... student", Meaning: "Main ... ka student hoon"},
						{Phrase: "and I built", Meaning: "aur maine banaya hai"},
						{Phrase: "to help learners practice", Meaning: "taaki learners practice kar sakein"},
					},
					NextStep: 0,
					Engine:   "local",
				}
			}
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Bahut badhiya! Ab apna role aur challenge clearly samjhane ke liye yeh line bolo:",
				SuggestedEnglish: "I worked on the backend and interface, and my main challenge was keeping voice responses fast.",
				WordByWord: []WordHint{
					{Phrase: "I worked on", Meaning: "Maine ... par kaam kiya"},
					{Phrase: "my main challenge was", Meaning: "meri sabse badi chunauti thi"},
					{Phrase: "keeping responses fast", Meaning: "jawab jaldi aur smooth rakhna"},
				},
				NextStep: 1,
				Engine:   "local",
			}
		}

		if reqData.Step == 0 {
			return TurnResponse{
				Mode:     "npc",
				NpcReply: "That sounds like a really useful project! Which part did you build yourself, and what was your biggest challenge?",
				NextStep: 1,
				Engine:   "local",
			}
		}
		return TurnResponse{
			Mode:      "npc",
			NpcReply:  "Great explanation — you explained that very clearly! Thank you for coming in today, we will be in touch soon.",
			NextStep:  2,
			Completed: true,
			Engine:    "local",
		}
	}

	if reqData.SceneID == "park" {
		if needsHelp {
			if reqData.Step == 0 {
				return TurnResponse{
					Mode:             "tutor",
					TutorHindi:       "Ghabra mat! Park me kisi se politely rasta puchne ke liye yeh simple English line bolo:",
					SuggestedEnglish: "Excuse me, could you tell me the way to the nearest metro station?",
					WordByWord: []WordHint{
						{Phrase: "Excuse me", Meaning: "Maaf kijiyega (polite start)"},
						{Phrase: "could you tell me", Meaning: "kya aap mujhe bata sakte hain"},
						{Phrase: "the way to", Meaning: "...jaane ka rasta"},
					},
					NextStep: 0,
					Engine:   "local",
				}
			}
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Bahut badhiya! Ab rasta samajhne ke baad thank you bolne ke liye yeh bolo:",
				SuggestedEnglish: "Got it, walk straight and turn right at the gate. Thank you so much!",
				WordByWord: []WordHint{
					{Phrase: "Got it", Meaning: "Samajh aa gaya"},
					{Phrase: "walk straight and turn right", Meaning: "seedhe jaakar right mudna hai"},
					{Phrase: "Thank you so much", Meaning: "Bahut dhanyavaad"},
				},
				NextStep: 1,
				Engine:   "local",
			}
		}

		if reqData.Step == 0 {
			return TurnResponse{
				Mode:     "npc",
				NpcReply: "Sure! Just walk straight out of the park gate, turn right on the main road, and the Metro Station is two minutes ahead. Got it?",
				NextStep: 1,
				Engine:   "local",
			}
		}
		return TurnResponse{
			Mode:      "npc",
			NpcReply:  "You're very welcome! Have a lovely walk ahead!",
			NextStep:  2,
			Completed: true,
			Engine:    "local",
		}
	}

	if reqData.SceneID == "taxi" {
		if needsHelp {
			if reqData.Step == 0 {
				return TurnResponse{
					Mode:             "tutor",
					TutorHindi:       "Ghabra mat! Driver ko apni jagah aur jaane ka puchne ke liye aise simple English bolo:",
					SuggestedEnglish: "Hello, I would like to go to the railway station. How much is the fare?",
					WordByWord: []WordHint{
						{Phrase: "I would like to go to", Meaning: "Mujhe ... jaana hai (polite)"},
						{Phrase: "the railway station", Meaning: "railway station"},
						{Phrase: "How much is the fare?", Meaning: "Kiraya kitna hoga?"},
					},
					NextStep: 0,
					Engine:   "local",
				}
			}
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Bahut badhiya! Ab kiraya confirm karke ride start karne ke liye yeh line bolo:",
				SuggestedEnglish: "Okay, that sounds fair. Please take the main road and drop me at the gate.",
				WordByWord: []WordHint{
					{Phrase: "That sounds fair", Meaning: "Yeh theek lag raha hai"},
					{Phrase: "Please take the main road", Meaning: "Kripya main road se chaliye"},
					{Phrase: "drop me at the gate", Meaning: "mujhe gate par utaar dena"},
				},
				NextStep: 1,
				Engine:   "local",
			}
		}

		if reqData.Step == 0 {
			return TurnResponse{
				Mode:     "npc",
				NpcReply: "Sure sir, I can take you there. The metered fare will be around 180 rupees. Should we start?",
				NextStep: 1,
				Engine:   "local",
			}
		}
		return TurnResponse{
			Mode:      "npc",
			NpcReply:  "Perfect, please hop in! We will reach in about 15 minutes. Have a great ride!",
			NextStep:  2,
			Completed: true,
			Engine:    "local",
		}
	}

	// Default: Cafe scene
	if needsHelp {
		if reqData.Step == 0 {
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Sunn, yaha tu thoda atak gaya — ghabra mat! Cafe me politely order karne ke liye yeh bolo:",
				SuggestedEnglish: "Hi, could I please have a cold coffee with less sugar?",
				WordByWord: []WordHint{
					{Phrase: "Could I please have", Meaning: "Kya mujhe mil sakta hai (polite)"},
					{Phrase: "a cold coffee", Meaning: "ek cold coffee"},
					{Phrase: "with less sugar", Meaning: "kam cheeni ke saath"},
				},
				NextStep: 0,
				Engine:   "local",
			}
		}
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Shabaash! Ab order confirm karke bill ya Wi-Fi puchne ke liye aise bolo:",
			SuggestedEnglish: "Medium size is great, thank you. Also, could you share the Wi-Fi password?",
			WordByWord: []WordHint{
				{Phrase: "Medium size is great", Meaning: "Medium size theek rahega"},
				{Phrase: "could you share", Meaning: "kya aap bata sakte hain"},
				{Phrase: "the Wi-Fi password", Meaning: "Wi-Fi ka password"},
			},
			NextStep: 1,
			Engine:   "local",
		}
	}

	if reqData.Step == 0 {
		return TurnResponse{
			Mode:     "npc",
			NpcReply: "Certainly sir! Would you like a medium or large size, and is there anything else I can get you?",
			NextStep: 1,
			Engine:   "local",
		}
	}
	return TurnResponse{
		Mode:      "npc",
		NpcReply:  "Got it! Your order will be ready in two minutes, and our Wi-Fi password is on the receipt. Enjoy!",
		NextStep:  2,
		Completed: true,
		Engine:    "local",
	}
}

func handleTurn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var reqData TurnRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	key := sarvamKey()
	if key != "" {
		if res, err := callSarvamTurn(key, reqData); err == nil {
			writeJSON(w, http.StatusOK, res)
			return
		} else {
			log.Printf("Sarvam turn fallback (%v)", err)
		}
	}

	writeJSON(w, http.StatusOK, localFallbackTurn(reqData))
}

func handleTTS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var reqData TTSRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil || strings.TrimSpace(reqData.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text is required"})
		return
	}

	key := sarvamKey()
	if key == "" {
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true})
		return
	}

	lang := reqData.LanguageCode
	speaker := "ritu_en_edtech"
	if reqData.Role == "tutor" {
		if lang == "" {
			lang = "hi-IN"
		}
		speaker = "kavya_hi_conversational"
	} else if lang == "" {
		lang = "en-IN"
	}

	body, _ := json.Marshal(map[string]any{
		"text":               reqData.Text,
		"language_code":      lang,
		"model":              "bulbul:v4-flash",
		"speaker":            speaker,
		"pace":               0.96,
		"speech_sample_rate": 24000,
	})

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/text-to-speech", bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil || resp.StatusCode >= 300 {
		if resp != nil {
			resp.Body.Close()
		}
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true})
		return
	}
	defer resp.Body.Close()

	var ttsResp struct {
		Audios []string `json:"audios"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ttsResp); err != nil || len(ttsResp.Audios) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"audioBase64": ttsResp.Audios[0],
		"format":      "wav",
		"engine":      "sarvam",
	})
}

func main() {
	loadDotEnv(".env")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/stt", handleSTT)
	mux.HandleFunc("/api/turn", handleTurn)
	mux.HandleFunc("/api/tts", handleTTS)

	log.Printf("Vartalaap Go server listening on :%s (sarvam=%v)", port, sarvamKey() != "")
	if err := http.ListenAndServe(":"+port, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
