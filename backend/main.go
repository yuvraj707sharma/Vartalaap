package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

type SavedSentence struct {
	English string `json:"english"`
	Hindi   string `json:"hindi"`
}

type ReportCard struct {
	ClarityScore       int             `json:"clarityScore"`
	ConfidenceScore    int             `json:"confidenceScore"`
	Strength           string          `json:"strength"`
	ImprovementTip     string          `json:"improvementTip"`
	BeforeLine         string          `json:"beforeLine,omitempty"`
	AfterLine          string          `json:"afterLine,omitempty"`
	ConsistencyVerdict string          `json:"consistencyVerdict,omitempty"`
	DifficultSentences []SavedSentence `json:"difficultSentences"`
	RealLifeTask       string          `json:"realLifeTask"`
}

type TurnRequest struct {
	SceneID            string    `json:"sceneId"`
	Goal               string    `json:"goal,omitempty"`
	History            []Message `json:"history"`
	UserText           string    `json:"userText"`
	FallbackTranscript string    `json:"fallbackTranscript,omitempty"`
	HesitationMs       int       `json:"hesitationMs"`
	Step               int       `json:"step"`
	HelpLevel          int       `json:"helpLevel"`      // 0 = none, 1 = hint shown, 2 = full coach shown
	MustRepeatSolo     bool      `json:"mustRepeatSolo"` // true when user must repeat without seeing coach text
	TwistPrompt        string    `json:"twistPrompt"`    // randomized surprise for this session
	SessionSeed        int64     `json:"sessionSeed"`
	IncludeAudio       bool      `json:"includeAudio,omitempty"`
	CoachLang          string    `json:"coachLang,omitempty"` // e.g. hi-IN, bn-IN, ta-IN, te-IN, mr-IN, gu-IN, kn-IN, ml-IN, pa-IN, od-IN
	DocumentContext    string    `json:"documentContext,omitempty"`
}

type TurnResponse struct {
	Mode             string      `json:"mode"` // "npc", "hint", or "tutor"
	Transcript       string      `json:"transcript,omitempty"`
	NpcReply         string      `json:"npcReply,omitempty"`
	HintText         string      `json:"hintText,omitempty"`
	TutorHindi       string      `json:"tutorHindi,omitempty"`
	SuggestedEnglish string      `json:"suggestedEnglish,omitempty"`
	WordByWord       []WordHint  `json:"wordByWord,omitempty"`
	MustRepeatSolo   bool        `json:"mustRepeatSolo"`
	NextHelpLevel    int         `json:"nextHelpLevel"`
	IsSurprise       bool        `json:"isSurprise"`
	NextStep         int         `json:"nextStep"`
	Completed        bool        `json:"completed"`
	ReportCard       *ReportCard `json:"reportCard,omitempty"`
	Engine           string      `json:"engine"` // "sarvam" or "local"
	ComposureScore   int         `json:"composureScore,omitempty"`
	StanceSignal     string      `json:"stanceSignal,omitempty"`
	AudioBase64      string      `json:"audioBase64,omitempty"`
	AudioFormat      string      `json:"audioFormat,omitempty"`
	AudioMimeType    string      `json:"audioMimeType,omitempty"`
	AudioSpeaker     string      `json:"audioSpeaker,omitempty"`
	AudioModel       string      `json:"audioModel,omitempty"`
	LatencyMs        int64       `json:"latencyMs,omitempty"`
}

type TTSRequest struct {
	Text         string `json:"text"`
	Role         string `json:"role"` // "npc" or "tutor"
	LanguageCode string `json:"languageCode"`
	SceneID      string `json:"sceneId,omitempty"`
	CoachLang    string `json:"coachLang,omitempty"`
}

type TranslateRequest struct {
	Text               string `json:"text"`
	SourceLanguageCode string `json:"sourceLanguageCode,omitempty"`
	TargetLanguageCode string `json:"targetLanguageCode"`
	Mode               string `json:"mode,omitempty"`
}

type coachLanguageSpec struct {
	Code    string
	Name    string
	TTSCode string
	STTCode string
	Speaker string
}

var coachLanguages = map[string]coachLanguageSpec{
	"hi-IN": {Code: "hi-IN", Name: "Hindi", TTSCode: "hi-IN", STTCode: "hi-IN", Speaker: "ishita_enhi_companion"},
	"bn-IN": {Code: "bn-IN", Name: "Bengali", TTSCode: "bn-IN", STTCode: "bn-IN", Speaker: "roopa_bn_conversational"},
	"ta-IN": {Code: "ta-IN", Name: "Tamil", TTSCode: "ta-IN", STTCode: "ta-IN", Speaker: "nila_ta_customer"},
	"te-IN": {Code: "te-IN", Name: "Telugu", TTSCode: "te-IN", STTCode: "te-IN", Speaker: "kavitha_te_conversation"},
	"mr-IN": {Code: "mr-IN", Name: "Marathi", TTSCode: "mr-IN", STTCode: "mr-IN", Speaker: "ishita_mr_conversational"},
	"gu-IN": {Code: "gu-IN", Name: "Gujarati", TTSCode: "gu-IN", STTCode: "gu-IN", Speaker: "pooja_gu_conversational"},
	"kn-IN": {Code: "kn-IN", Name: "Kannada", TTSCode: "kn-IN", STTCode: "kn-IN", Speaker: "chaitra_kn_conversation"},
	"ml-IN": {Code: "ml-IN", Name: "Malayalam", TTSCode: "ml-IN", STTCode: "ml-IN", Speaker: "anagha_ml_companion"},
	"pa-IN": {Code: "pa-IN", Name: "Punjabi", TTSCode: "pa-IN", STTCode: "pa-IN", Speaker: "anand_pa_conversation"},
	"od-IN": {Code: "od-IN", Name: "Odia", TTSCode: "od-IN", STTCode: "or-IN", Speaker: "rashmita_or_companion"},
}

func resolveCoachLanguage(code string) coachLanguageSpec {
	if spec, ok := coachLanguages[strings.TrimSpace(code)]; ok {
		return spec
	}
	return coachLanguages["hi-IN"]
}

var httpClient = buildHTTPClient()

func buildAndroidSafeNetwork() (func(ctx context.Context, network, address string) (net.Conn, error), *tls.Config) {
	var dialFn func(ctx context.Context, network, address string) (net.Conn, error)
	var tlsCfg *tls.Config

	if _, err := os.Stat("/etc/resolv.conf"); err != nil {
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: 4 * time.Second}
				return d.DialContext(ctx, "udp", "1.1.1.1:53")
			},
		}
		dialer := &net.Dialer{Timeout: 10 * time.Second, Resolver: resolver}
		dialFn = dialer.DialContext
	}

	if _, err := os.Stat("/system/etc/security/cacerts"); err == nil {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if entries, err := os.ReadDir("/system/etc/security/cacerts"); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				if pemBytes, err := os.ReadFile(filepath.Join("/system/etc/security/cacerts", entry.Name())); err == nil {
					pool.AppendCertsFromPEM(pemBytes)
				}
			}
			tlsCfg = &tls.Config{RootCAs: pool}
		}
	}

	return dialFn, tlsCfg
}

func buildHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 40
	transport.MaxIdleConnsPerHost = 20
	transport.IdleConnTimeout = 90 * time.Second

	dialFn, tlsCfg := buildAndroidSafeNetwork()
	if dialFn != nil {
		transport.DialContext = dialFn
	}
	if tlsCfg != nil {
		transport.TLSClientConfig = tlsCfg
	}

	return &http.Client{Timeout: 28 * time.Second, Transport: transport}
}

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
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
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
		"userBudgetInr":    float64(userBudgetLimitPaise()) / 100.0,
	})
}

func cleanAudioFileAndMIME(filename, rawContentType string) (string, string) {
	baseType := strings.ToLower(strings.TrimSpace(strings.Split(rawContentType, ";")[0]))
	ext := strings.ToLower(filepath.Ext(filename))

	switch {
	case strings.Contains(baseType, "mp4") || strings.Contains(baseType, "m4a") || ext == ".mp4" || ext == ".m4a":
		return "speech.mp4", "audio/mp4"
	case strings.Contains(baseType, "ogg") || ext == ".ogg":
		return "speech.ogg", "audio/ogg"
	case strings.Contains(baseType, "mpeg") || strings.Contains(baseType, "mp3") || ext == ".mp3":
		return "speech.mp3", "audio/mpeg"
	case strings.Contains(baseType, "wav") || ext == ".wav":
		return "speech.wav", "audio/wav"
	default:
		return "speech.webm", "audio/webm"
	}
}

func transcribeSarvamAudio(key string, audioBytes []byte, filename, rawContentType string) (string, string, error) {
	cleanName, cleanMIME := cleanAudioFileAndMIME(filename, rawContentType)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, cleanName))
	hdr.Set("Content-Type", cleanMIME)
	part, err := writer.CreatePart(hdr)
	if err != nil {
		return "", "", err
	}
	if _, err := part.Write(audioBytes); err != nil {
		return "", "", err
	}
	_ = writer.WriteField("model", "saaras:v4")
	_ = writer.WriteField("mode", "codemix")
	_ = writer.Close()

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/speech-to-text", &body)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("stt status %d: %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		Transcript   string `json:"transcript"`
		LanguageCode string `json:"language_code"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", err
	}
	return strings.TrimSpace(parsed.Transcript), parsed.LanguageCode, nil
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

	audioBytes, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	estCost := calcSTTCostPaise(len(audioBytes))
	if !checkSarvamBudget(w, r, estCost) {
		return
	}

	transcript, langCode, err := transcribeSarvamAudio(key, audioBytes, header.Filename, header.Header.Get("Content-Type"))
	if err != nil {
		log.Printf("Sarvam STT failed: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	debitSarvamBudget(w, r, estCost)
	writeJSON(w, http.StatusOK, map[string]any{
		"transcript":   transcript,
		"languageCode": langCode,
		"engine":       "sarvam",
	})
}

type prismResult struct {
	NeedsCoach     bool
	Quality        string
	ComposureScore int
	StanceSignal   string
}

func checkPrismFluency(key, sceneID, priorUserLine, userText string, hesitationMs int) prismResult {
	stateStr := fmt.Sprintf("Scene: %s. HesitationMs: %d.", sceneID, hesitationMs)
	if priorUserLine != "" {
		stateStr += fmt.Sprintf(" PriorTurnUserSaid: %q.", priorUserLine)
	}
	stateStr += fmt.Sprintf(" CurrentLearnerSaid: %q", userText)

	payload := map[string]any{
		"model": "sarvam-prism",
		"state": stateStr,
		"questions": map[string]any{
			"needs_coach": map[string]any{
				"type":         "noul",
				"instructions": "Did the learner switch away from English (into Hindi, Hinglish, Punjabi, Tamil, Bengali, Telugu, Marathi, Gujarati, Kannada, Malayalam, Odia, or any Indian language), ask the coach what was said or how to reply, freeze/stutter, or fail to form a clear English reply?",
			},
			"quality": map[string]any{
				"type":         "choice",
				"instructions": "Classify the spoken English attempt.",
				"criteria": map[string]string{
					"fluent":   "Clear natural English response appropriate for the scene",
					"hinglish": "Switched to an Indian language, Hinglish, or asked coach for help",
					"stutter":  "Frozen, very short fragment, or heavy hesitation",
					"unclear":  "Non-English text, off-topic, or unintelligible attempt",
				},
			},
			"held_stance": map[string]any{
				"type":         "noul",
				"instructions": "Did the learner respond with composure, hold a clear consistent stance without contradicting their prior turn, and handle pushback well?",
			},
			"bias_or_trap": map[string]any{
				"type":         "choice",
				"instructions": "Evaluate consistency and resistance to conversational pressure or framing.",
				"criteria": map[string]string{
					"composed":       "Held ground calmly and replied clearly and consistently",
					"contradicted":   "Contradicted their earlier statement or standard under pressure",
					"caved_pressure": "Backed down or accepted an unfair framing/pivot too passively",
					"needs_rescue":   "Froze, stalled, or switched away from English",
				},
			},
		},
	}

	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/v2/systemone", bytes.NewReader(b))
	if err != nil {
		log.Printf("Sarvam Prism request build failed: %v", err)
		return prismResult{ComposureScore: 76, StanceSignal: "composed"}
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("Sarvam Prism call failed: %v", err)
		return prismResult{ComposureScore: 76, StanceSignal: "composed"}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		log.Printf("Sarvam Prism returned %d: %s", resp.StatusCode, string(raw))
		return prismResult{ComposureScore: 76, StanceSignal: "composed"}
	}

	var out struct {
		Answers struct {
			NeedsCoach struct {
				Noul float64 `json:"noul"`
			} `json:"needs_coach"`
			Quality struct {
				Choice string `json:"choice"`
			} `json:"quality"`
			HeldStance struct {
				Noul float64 `json:"noul"`
			} `json:"held_stance"`
			BiasOrTrap struct {
				Choice string `json:"choice"`
			} `json:"bias_or_trap"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		log.Printf("Sarvam Prism decode failed: %v", err)
		return prismResult{ComposureScore: 76, StanceSignal: "composed"}
	}

	score := int(math.Round(out.Answers.HeldStance.Noul * 100))
	if score < 25 {
		score = 25
	} else if score > 98 {
		score = 98
	}
	signal := out.Answers.BiasOrTrap.Choice
	if signal == "" {
		signal = "composed"
	}

	quality := strings.TrimSpace(out.Answers.Quality.Choice)
	needsCoach := out.Answers.NeedsCoach.Noul > 0.5 ||
		signal == "needs_rescue" ||
		(quality != "" && quality != "fluent")

	return prismResult{
		NeedsCoach:     needsCoach,
		Quality:        quality,
		ComposureScore: score,
		StanceSignal:   signal,
	}
}

func defaultSceneGoal(sceneID string) string {
	switch sceneID {
	case "office":
		return "Introduce yourself and explain your project"
	case "park":
		return "Ask for directions to the nearest Metro Station"
	case "public_speaking":
		return "Pitch an idea clearly and handle a live audience question"
	case "debate":
		return "State your argument clearly and counter a sharp rebuttal"
	case "networking":
		return "Introduce yourself naturally and keep a 2-way chat going"
	default:
		return "Order a cold coffee with less sugar"
	}
}

func sceneBrief(sceneID, goal, twist string) string {
	switch sceneID {
	case "office":
		return fmt.Sprintf("You are a friendly technical interviewer at an IT office in Jaipur. The learner's goal is %q. Keep dialogue fresh and conversational. On step 1, inject this surprise follow-up naturally: %q. Complete after the user answers step 1 cleanly.", goal, twist)
	case "park":
		return fmt.Sprintf("You are a friendly local sitting on a bench at Jaipur City Park. The learner's goal is %q. Keep dialogue warm and natural. On step 1, inject this surprise wrinkle naturally: %q. Complete after the user responds to step 1 cleanly.", goal, twist)
	case "public_speaking":
		return fmt.Sprintf("You are an engaged audience member / host at a startup pitch & public speaking meetup. The learner's goal is %q. Ask the user to pitch their idea in 2-3 sentences, then on step 1 throw this unexpected audience question: %q. Complete after they handle the question.", goal, twist)
	case "debate":
		return fmt.Sprintf("You are a polite debate partner on a stage discussing 'Will AI replace human teachers?'. The learner's goal is %q. Acknowledge their opening stance, then on step 1 give this sharp counter-argument: %q. Complete after they rebut cleanly.", goal, twist)
	case "networking":
		return fmt.Sprintf("You are a senior product builder at a tech networking mixer. The learner's goal is %q. Chat naturally, ask what they are working on, and on step 1 add this conversational curveball: %q. Complete after they respond warmly.", goal, twist)
	default:
		return fmt.Sprintf("You are a friendly barista at Chai & Cafe in Jaipur. The learner's goal is %q. Keep every session conversational and fresh. On step 1, inject this surprise twist naturally: %q. Complete after the user adapts and replies cleanly.", goal, twist)
	}
}

var hinglishKeywords = []string{
	"bhai", "bhaiya", "ek", "dena", "chahiye", "mujhe", "kitna", "paisa",
	"rupay", "jana", "jaana", "cheeni", "kam", "meetha", "kardo",
	"batao", "madad", "kaise", "samajh", "uh", "umm", "uhh", "ummm",
	"kidhar", "kaha", "kahan", "rasta", "raasta", "maine", "banaya", "kaam", "matlab",
	"haan", "nahi", "kya", "acha", "achha", "bolo", "bolu", "karna",
}

var hinglishPhrases = []string{
	"kar do", "kya bolu", "mera naam",
}

func containsWholeToken(text string, words []string, phrases []string) bool {
	lower := strings.ToLower(text)
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	tokens := strings.FieldsFunc(lower, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	tokenSet := make(map[string]struct{}, len(tokens))
	for _, tok := range tokens {
		tokenSet[tok] = struct{}{}
	}
	for _, w := range words {
		if _, ok := tokenSet[w]; ok {
			return true
		}
	}
	return false
}

func containsNonLatinIndianScript(text string) bool {
	for _, r := range text {
		if r >= 0x0900 && r <= 0x0D7F {
			return true
		}
	}
	return false
}

var coachQuestionPhrases = []string{
	"what did he say", "what did she say", "what did they say", "what was that",
	"how to reply", "how do i reply", "how to say", "how do i say",
	"kya bola", "kya boli", "kaise bolu", "kaise bolun", "matlab kya",
	"english me kaise", "hindi coach", "punjabi coach", "help me",
}

func wantsDirectCoach(text string) bool {
	if containsNonLatinIndianScript(text) {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(text))
	for _, phrase := range coachQuestionPhrases {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func isStuckOrHinglish(text string, hesitationMs int) bool {
	trimmed := strings.TrimSpace(text)
	return trimmed == "" ||
		len(strings.Fields(trimmed)) <= 1 ||
		hesitationMs > 2500 ||
		containsNonLatinIndianScript(trimmed) ||
		wantsDirectCoach(trimmed) ||
		containsWholeToken(trimmed, hinglishKeywords, hinglishPhrases)
}

func extractJSONObject(raw string) string {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}

func callSarvamChat(key string, msgs []map[string]string, maxTokens int) (string, error) {
	chatBody, _ := json.Marshal(map[string]any{
		"model":           "sarvam-105b-conversations",
		"messages":        msgs,
		"temperature":     0.65,
		"max_tokens":      maxTokens,
		"response_format": map[string]string{"type": "json_object"},
	})

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/v2/chat/completions", bytes.NewReader(chatBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("sarvam chat error %d: %s", resp.StatusCode, string(raw))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &chatResp); err != nil || len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("empty sarvam chat response")
	}
	return strings.TrimSpace(chatResp.Choices[0].Message.Content), nil
}

func sceneContextLabel(sceneID string) string {
	switch sceneID {
	case "office":
		return "an IT job interview in English (introducing yourself, explaining your project, and answering follow-ups)"
	case "park":
		return "asking a friendly local for directions in English at a city park"
	case "public_speaking":
		return "delivering a short public speaking pitch and answering an audience question"
	case "debate":
		return "participating in a polite English debate and replying to a counter-argument"
	case "networking":
		return "making natural small talk and networking at a tech meetup"
	default:
		return "ordering a drink or replying to the barista at a cafe in English"
	}
}

func runSarvamHint(key, ctxLabel, goal, lastNpc, userPrompt string, step int, coachLang coachLanguageSpec) (*TurnResponse, error) {
	langInstruction := fmt.Sprintf("natural spoken %s written strictly in %s native script (for example, do not reply in Hindi if %s was requested)", coachLang.Name, coachLang.Name, coachLang.Name)
	if coachLang.Code == "hi-IN" {
		langInstruction = "simple everyday Hinglish/English"
	}
	stepGuidance := fmt.Sprintf("The learner's exact mission/task right now is: %q. Your hint MUST point them directly toward completing THIS exact task (never invent a different drink/topic).", goal)
	if step > 0 {
		stepGuidance = fmt.Sprintf("The learner's original task was %q, and the other person just asked/threw this twist: %q. Your hint MUST help them respond directly to THAT twist without repeating the full sentence.", goal, lastNpc)
	}
	sys := fmt.Sprintf(`You are an English speaking tutor helping an Indian learner practice %s.
The other person just asked: %q.
%s
The learner hesitated or asked for a quick clue: %q.
Give ONE short, encouraging hint in %s telling the learner HOW to start their reply without giving away the full sentence.
Return ONLY valid JSON: {"hintText": "..."}`, ctxLabel, lastNpc, stepGuidance, userPrompt, langInstruction)
	fullMsgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": userPrompt},
	}

	rawContent, err := callSarvamChat(key, fullMsgs, 140)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		HintText string `json:"hintText"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); err != nil || strings.TrimSpace(parsed.HintText) == "" {
		if strings.TrimSpace(rawContent) == "" {
			return nil, fmt.Errorf("empty hint content")
		}
		parsed.HintText = strings.TrimSpace(rawContent)
	}
	return &TurnResponse{
		Mode:          "hint",
		HintText:      parsed.HintText,
		NextHelpLevel: 1,
		NextStep:      step,
		Engine:        "sarvam",
	}, nil
}

func runSarvamTutor(key, ctxLabel, goal, lastNpc, userPrompt string, step int, coachLang coachLanguageSpec) (*TurnResponse, error) {
	styleRule := fmt.Sprintf("Write tutorHindi STRICTLY in natural spoken %s using %s native script (NEVER Hindi unless %s is Hindi) so text-to-speech pronounces it natively! Warmly explain in 1-2 short sentences", coachLang.Name, coachLang.Name, coachLang.Name)
	if coachLang.Code == "hi-IN" {
		styleRule = `Write tutorHindi in warm natural conversational Hindi using Devanagari script for Hindi words and Latin script for English words (e.g. "सुनो, घबराओ मत! उन्होंने पूछा कि आप क्या order करना चाहेंगे। अब English में ऐसे बोलो:") so Hindi-English speech sounds completely natural.`
	}
	taskRule := fmt.Sprintf("CRITICAL TASK RULE: The learner's EXACT required task is: %q. Your suggestedEnglish MUST accomplish THAT exact task verbatim (for example, if the task is 'Order a cold coffee with less sugar', order a cold coffee with less sugar — NEVER suggest cappuccino, tea, or a different item!).", goal)
	if step > 0 {
		taskRule = fmt.Sprintf("CRITICAL TWIST RULE: The learner's original task was %q, and the other person just replied with this curveball: %q. Your suggestedEnglish MUST respond directly and naturally to THAT exact curveball!", goal, lastNpc)
	}
	sys := fmt.Sprintf(`You are a warm, friendly %s-speaking English Coach helping an Indian learner practice %s.
The other person just asked: %q.
%s
The learner froze, asked what was said, or spoke in their own language: %q.
COACH BEHAVIOR: If the learner asked what the other person said (e.g. "kya bola?" / "ਕੀ ਬੋਲਿਆ ਸੀ?" / "what did he say?") or asked how to answer, FIRST briefly translate/explain the other person's last sentence in %s, THEN show them what to say next.
%s, give ONE natural English reply (suggestedEnglish) for them to say next, and 3 concise English-to-%s phrase meanings in %s.
Return ONLY valid JSON:
{"tutorHindi": "...", "suggestedEnglish": "...", "wordByWord": [{"phrase": "...", "meaning": "..."}]}`, coachLang.Name, ctxLabel, lastNpc, taskRule, userPrompt, coachLang.Name, styleRule, coachLang.Name, coachLang.Name)
	fullMsgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": userPrompt},
	}

	rawContent, err := callSarvamChat(key, fullMsgs, 340)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		TutorHindi       string     `json:"tutorHindi"`
		SuggestedEnglish string     `json:"suggestedEnglish"`
		WordByWord       []WordHint `json:"wordByWord"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); err != nil || parsed.SuggestedEnglish == "" {
		return nil, fmt.Errorf("invalid tutor json: %s", rawContent)
	}
	return &TurnResponse{
		Mode:             "tutor",
		TutorHindi:       parsed.TutorHindi,
		SuggestedEnglish: parsed.SuggestedEnglish,
		WordByWord:       parsed.WordByWord,
		MustRepeatSolo:   true,
		NextHelpLevel:    2,
		NextStep:         step,
		Engine:           "sarvam",
	}, nil
}

func defaultSceneTwist(sceneID string) string {
	switch sceneID {
	case "office":
		return "Interesting project! Quick curveball though: why would someone use your app instead of a normal chatbot?"
	case "park":
		return "I can help! Just a heads-up though, the east park gate is closed for repairs today — do you mind taking the slightly longer side lane?"
	case "public_speaking":
		return "Great opening! Quick audience question: how do you keep users coming back after day three?"
	case "debate":
		return "Fair opening! Yet AI tutors never get tired and scale to millions — why keep human teachers at the center?"
	case "networking":
		return "Oh nice! Funny coincidence, I have to run in two minutes — give me the 1-line version of why your work matters!"
	default:
		return "Oh! Sorry, we just ran out of that — would you like a close alternative from our menu instead?"
	}
}

func runSarvamNPCTurn(key string, reqData TurnRequest, brief, twist, userPrompt string, msgs []map[string]string, coachLang coachLanguageSpec) (*TurnResponse, error) {
	if reqData.Step == 0 {
		sys := fmt.Sprintf(`%s
Variation seed: %d. The learner just spoke in English: %q.
CRITICAL CONVERSATION RULES:
1. Respond DIRECTLY and naturally to what the learner ACTUALLY just said/ordered/asked (for example, if they ordered hot chocolate and chips, respond accurately about hot chocolate and chips — never invent an unrelated item!).
2. Keep it to 1-2 short spoken sentences and naturally weave in a realistic curveball/follow-up inspired by: %q.
Return ONLY valid JSON: {"npcReply": "..."}`, brief, reqData.SessionSeed, userPrompt, twist)
		fullMsgs := append([]map[string]string{{"role": "system", "content": sys}}, msgs...)
		fullMsgs = append(fullMsgs, map[string]string{"role": "user", "content": userPrompt})

		rawContent, err := callSarvamChat(key, fullMsgs, 200)
		if err != nil {
			return nil, err
		}
		var parsed struct {
			NpcReply string `json:"npcReply"`
		}
		if err := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); err != nil || strings.TrimSpace(parsed.NpcReply) == "" {
			if strings.TrimSpace(rawContent) == "" {
				return nil, fmt.Errorf("empty npc reply")
			}
			parsed.NpcReply = strings.TrimSpace(rawContent)
		}
		return &TurnResponse{
			Mode:           "npc",
			NpcReply:       parsed.NpcReply,
			IsSurprise:     true,
			NextHelpLevel:  0,
			MustRepeatSolo: false,
			NextStep:       1,
			Engine:         "sarvam",
		}, nil
	}

	mustWrapUp := reqData.Step >= 2
	wrapGuidance := `If the learner cleanly answered your question/curveball and the conversation has reached a natural conclusion, set "shouldComplete": true and generate "reportCard". If you are asking another follow-up question that still needs their reply (like "Would you like two cups of hot chocolate instead?"), set "shouldComplete": false and omit "reportCard".`
	if mustWrapUp {
		wrapGuidance = `This is the closing turn: set "shouldComplete": true, wrap up warmly in 1-2 sentences, and include the full "reportCard".`
	}

	sys := fmt.Sprintf(`%s
Respond directly and accurately to the learner's latest reply: %q.
%s
Return ONLY valid JSON matching:
{
  "npcReply": "...",
  "shouldComplete": true,
  "reportCard": {
    "clarityScore": 8,
    "confidenceScore": 9,
    "strength": "one concise strength grounded in what the learner actually said",
    "improvementTip": "one concise practical tip",
    "beforeLine": "short quote of what the learner actually said",
    "afterLine": "a sharper, confident English version of that same reply",
    "consistencyVerdict": "1-sentence check on how calmly and consistently they handled the twist",
    "difficultSentences": [{"english": "...", "hindi": "natural translation in %s"}],
    "realLifeTask": "one small real-world challenge today"
  }
}`, brief, userPrompt, wrapGuidance, coachLang.Name)
	fullMsgs := append([]map[string]string{{"role": "system", "content": sys}}, msgs...)
	fullMsgs = append(fullMsgs, map[string]string{"role": "user", "content": userPrompt})

	rawContent, err := callSarvamChat(key, fullMsgs, 720)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		NpcReply       string      `json:"npcReply"`
		ShouldComplete *bool       `json:"shouldComplete"`
		ReportCard     *ReportCard `json:"reportCard"`
	}
	if uErr := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); uErr != nil || strings.TrimSpace(parsed.NpcReply) == "" {
		// Never throw away a valid plain-text Sarvam NPC reply!
		cleanPlain := strings.TrimSpace(rawContent)
		if cleanPlain == "" || strings.HasPrefix(cleanPlain, "{") {
			return nil, fmt.Errorf("invalid completion json: %s", rawContent)
		}
		fb := localFallbackTurn(reqData)
		if !mustWrapUp {
			return &TurnResponse{
				Mode:          "npc",
				NpcReply:      cleanPlain,
				NextHelpLevel: 0,
				NextStep:      reqData.Step + 1,
				Completed:     false,
				Engine:        "sarvam",
			}, nil
		}
		return &TurnResponse{
			Mode:          "npc",
			NpcReply:      cleanPlain,
			NextHelpLevel: 0,
			NextStep:      reqData.Step + 1,
			Completed:     true,
			ReportCard:    fb.ReportCard,
			Engine:        "sarvam",
		}, nil
	}

	complete := mustWrapUp || (parsed.ShouldComplete != nil && *parsed.ShouldComplete && parsed.ReportCard != nil)
	if !complete && parsed.ReportCard != nil && parsed.ShouldComplete == nil {
		complete = true
	}
	if complete && parsed.ReportCard == nil {
		fb := localFallbackTurn(reqData)
		parsed.ReportCard = fb.ReportCard
	}
	return &TurnResponse{
		Mode:          "npc",
		NpcReply:      parsed.NpcReply,
		NextHelpLevel: 0,
		NextStep:      reqData.Step + 1,
		Completed:     complete,
		ReportCard:    parsed.ReportCard,
		Engine:        "sarvam",
	}, nil
}

func callSarvamTurn(key string, reqData TurnRequest) (*TurnResponse, error) {
	twist := strings.TrimSpace(reqData.TwistPrompt)
	if twist == "" {
		twist = defaultSceneTwist(reqData.SceneID)
	}
	goal := strings.TrimSpace(reqData.Goal)
	if goal == "" {
		goal = defaultSceneGoal(reqData.SceneID)
	}
	brief := sceneBrief(reqData.SceneID, goal, twist)
	if docCtx := strings.TrimSpace(reqData.DocumentContext); docCtx != "" {
		if len(docCtx) > 1600 {
			docCtx = docCtx[:1600]
		}
		brief += fmt.Sprintf(" The learner uploaded their own resume/notes excerpt: %q. Ground your follow-up question or Feynman misconception directly in this material.", docCtx)
	}
	ctxLabel := sceneContextLabel(reqData.SceneID)

	lastNpc := ""
	priorUser := ""
	for i := len(reqData.History) - 1; i >= 0; i-- {
		if lastNpc == "" && reqData.History[i].Role == "npc" {
			lastNpc = reqData.History[i].Text
		}
		if priorUser == "" && reqData.History[i].Role == "user" {
			priorUser = reqData.History[i].Text
		}
	}

	msgs := make([]map[string]string, 0, len(reqData.History))
	for _, h := range reqData.History {
		role := "user"
		if h.Role == "npc" {
			role = "assistant"
		}
		msgs = append(msgs, map[string]string{"role": role, "content": h.Text})
	}
	userPrompt := strings.TrimSpace(reqData.UserText)
	if userPrompt == "" {
		userPrompt = "[Learner hesitated or clicked Help]"
	}

	coachLang := resolveCoachLanguage(reqData.CoachLang)

	// Fast path: if obvious hesitation, Indian language speech, or coach question, skip redundant Prism round-trip and immediately run coaching.
	if isStuckOrHinglish(reqData.UserText, reqData.HesitationMs) {
		var res *TurnResponse
		var err error
		if reqData.HelpLevel == 0 && !wantsDirectCoach(reqData.UserText) {
			res, err = runSarvamHint(key, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, coachLang)
		} else {
			res, err = runSarvamTutor(key, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, coachLang)
		}
		if res != nil {
			res.ComposureScore = 40
			res.StanceSignal = "needs_rescue"
		}
		return res, err
	}

	// Parallel path: run Prism fluency + consistency check alongside optimistic NPC generation (zero added latency).
	var (
		wg     sync.WaitGroup
		prism  prismResult
		npcRes *TurnResponse
		npcErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		prism = checkPrismFluency(key, reqData.SceneID, priorUser, reqData.UserText, reqData.HesitationMs)
	}()
	go func() {
		defer wg.Done()
		npcRes, npcErr = runSarvamNPCTurn(key, reqData, brief, twist, userPrompt, msgs, coachLang)
	}()
	wg.Wait()

	if prism.NeedsCoach {
		var res *TurnResponse
		var err error
		if reqData.HelpLevel == 0 && !wantsDirectCoach(reqData.UserText) {
			res, err = runSarvamHint(key, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, coachLang)
		} else {
			res, err = runSarvamTutor(key, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, coachLang)
		}
		if res != nil {
			res.ComposureScore = prism.ComposureScore
			res.StanceSignal = prism.StanceSignal
		}
		return res, err
	}
	if npcRes != nil {
		npcRes.ComposureScore = prism.ComposureScore
		npcRes.StanceSignal = prism.StanceSignal
		if npcRes.ReportCard != nil {
			if prism.StanceSignal == "contradicted" {
				npcRes.ReportCard.ConsistencyVerdict = "Sarvam Prism spotted a contradiction between your opening stance and your reply under pressure. Keep your core argument anchored!"
			} else if prism.StanceSignal == "caved_pressure" {
				npcRes.ReportCard.ConsistencyVerdict = "Sarvam Prism flagged that you softened or conceded your stance under pushback—practice holding firm politely."
			}
		}
	}
	return npcRes, npcErr
}

func containsAny(text string, words []string) bool {
	return containsWholeToken(text, words, nil)
}

func pickVariant(seed int64, step int, items []string) string {
	if len(items) == 0 {
		return ""
	}
	r := rand.New(rand.NewSource(seed + int64(step*37) + time.Now().UnixNano()%5))
	return items[r.Intn(len(items))]
}

var localCoachIntros = map[string]string{
	"bn-IN": "চিন্তা করবেন না! আপনি ঠিক এভাবে ইংরেজিতে উত্তর দিতে পারেন:",
	"ta-IN": "கவலைப்படாதீர்கள்! இதை ஆங்கிலத்தில் இப்படிச் சொல்லலாம்:",
	"te-IN": "కంగారు పడకండి! దీన్ని ఇంగ్లీషులో ఇలా చెప్పవచ్చు:",
	"mr-IN": "काळजी करू नका! हे इंग्रजीत असे बोलता येईल:",
	"gu-IN": "ચિંતા ન કરો! તમે આને અંગ્રેજીમાં આ રીતે કહી શકો છો:",
	"kn-IN": "ಚಿಂತಿಸಬೇಡಿ! ಇದನ್ನು ಇಂಗ್ಲಿಷ್‌ನಲ್ಲಿ ಹೀಗೆ ಹೇಳಬಹುದು:",
	"ml-IN": "വിഷമിക്കേണ്ട! ഇത് ഇംഗ്ലീഷിൽ ഇങ്ങനെ പറയാം:",
	"pa-IN": "ਘਬਰਾਓ ਨਾ! ਤੁਸੀਂ ਇਸ ਦਾ ਜਵਾਬ ਅੰਗਰੇਜ਼ੀ ਵਿੱਚ ਇਸ ਤਰ੍ਹਾਂ ਦੇ ਸਕਦੇ ਹੋ:",
	"od-IN": "ଚିନ୍ତା କରନ୍ତୁ ନାହିଁ! ଏହାକୁ ଇଂରାଜୀରେ ଏପରି କହିପାରିବେ:",
}

func localSceneTutorTemplate(sceneID string, step int) TurnResponse {
	switch sceneID {
	case "office":
		if step == 0 {
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Sunn, ghabra mat! Interviewer ko apna intro aur project simple aur clear English me aise bolo:",
				SuggestedEnglish: "Hi, I am a computer science student and I built a voice coach app to help learners speak English.",
				WordByWord: []WordHint{
					{Phrase: "I am a ... student", Meaning: "Main ... ka student hoon"},
					{Phrase: "I built a voice coach", Meaning: "Maine ek voice coach banaya"},
					{Phrase: "to help learners speak", Meaning: "taaki learners bol sakein"},
				},
				MustRepeatSolo: true,
				NextHelpLevel:  2,
				NextStep:       0,
				Engine:         "local",
			}
		}
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Ab unke surprise question ka jawab confidence ke saath aise do:",
			SuggestedEnglish: "Because real conversations move fast, so our app coaches you in Hindi the moment you freeze.",
			WordByWord: []WordHint{
				{Phrase: "Because real conversations", Meaning: "Kyunki asli baatcheet"},
				{Phrase: "move fast", Meaning: "tez chalti hai"},
				{Phrase: "the moment you freeze", Meaning: "jaise hi aap rukte ho"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       1,
			Engine:         "local",
		}
	case "park":
		if step == 0 {
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Ghabra mat! Park me kisi se politely rasta puchne ke liye yeh line bolo:",
				SuggestedEnglish: "Excuse me, could you please tell me the way to the nearest metro station?",
				WordByWord: []WordHint{
					{Phrase: "Excuse me", Meaning: "Maaf kijiyega (polite)"},
					{Phrase: "could you tell me", Meaning: "kya aap bata sakte hain"},
					{Phrase: "the way to", Meaning: "...jaane ka rasta"},
				},
				MustRepeatSolo: true,
				NextHelpLevel:  2,
				NextStep:       0,
				Engine:         "local",
			}
		}
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Bahut badhiya! Gate band hone ke surprise par aise pucho:",
			SuggestedEnglish: "No problem, I can walk a bit extra. Which alternate gate should I take?",
			WordByWord: []WordHint{
				{Phrase: "No problem", Meaning: "Koi baat nahi"},
				{Phrase: "walk a bit extra", Meaning: "thoda zyada chal sakta hoon"},
				{Phrase: "alternate gate", Meaning: "doosra rasta / gate"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       1,
			Engine:         "local",
		}
	case "public_speaking":
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Stage par confidence dikhane ke liye apni baat chhoti aur sharp lines me aise rakho:",
			SuggestedEnglish: "Great question! Even a five-minute daily voice session builds real-world confidence faster than reading books.",
			WordByWord: []WordHint{
				{Phrase: "Great question", Meaning: "Bahut achha sawaal"},
				{Phrase: "builds real-world confidence", Meaning: "asli confidence badhata hai"},
				{Phrase: "faster than", Meaning: "...se zyada tezi se"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       step,
			Engine:         "local",
		}
	case "debate":
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Debate me saamne wale ki baat maan kar apna point aise strong rakho:",
			SuggestedEnglish: "That is a fair point, however AI tutors give shy students a judgment-free space to practice daily.",
			WordByWord: []WordHint{
				{Phrase: "That is a fair point", Meaning: "Aapki baat sahi hai"},
				{Phrase: "however", Meaning: "lekin / phir bhi"},
				{Phrase: "judgment-free space", Meaning: "bina dar ke practice ki jagah"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       step,
			Engine:         "local",
		}
	case "networking":
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Meetup me natural conversation badhane ke liye apna kaam bata kar unse sawaal pucho:",
			SuggestedEnglish: "Nice to meet you! I am working on voice AI tools — what kind of projects are you building lately?",
			WordByWord: []WordHint{
				{Phrase: "Nice to meet you", Meaning: "Aapse milkar achha laga"},
				{Phrase: "I am working on", Meaning: "Main ... par kaam kar raha hoon"},
				{Phrase: "what are you building lately", Meaning: "aajkal aap kya bana rahe hain"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       step,
			Engine:         "local",
		}
	default: // cafe
		if step == 0 {
			return TurnResponse{
				Mode:             "tutor",
				TutorHindi:       "Sunn, yaha tu thoda atak gaya — ghabra mat! Cafe me politely order aise karte hain:",
				SuggestedEnglish: "Hi, could I please get a cold coffee with less sugar?",
				WordByWord: []WordHint{
					{Phrase: "Could I please get", Meaning: "Kya mujhe mil sakta hai"},
					{Phrase: "a cold coffee", Meaning: "ek cold coffee"},
					{Phrase: "with less sugar", Meaning: "kam cheeni ke saath"},
				},
				MustRepeatSolo: true,
				NextHelpLevel:  2,
				NextStep:       0,
				Engine:         "local",
			}
		}
		return TurnResponse{
			Mode:             "tutor",
			TutorHindi:       "Koi baat nahi, cold coffee khatam ho gayi! Ab doosri drink aise choose karo:",
			SuggestedEnglish: "That is totally fine, I will take an iced tea with less ice instead, please.",
			WordByWord: []WordHint{
				{Phrase: "That is totally fine", Meaning: "Bilkul theek hai"},
				{Phrase: "I will take ... instead", Meaning: "Main iske badle ... lunga"},
				{Phrase: "with less ice", Meaning: "kam barf ke saath"},
			},
			MustRepeatSolo: true,
			NextHelpLevel:  2,
			NextStep:       1,
			Engine:         "local",
		}
	}
}

func localFallbackTurn(reqData TurnRequest) TurnResponse {
	text := strings.TrimSpace(reqData.UserText)
	needsHelp := isStuckOrHinglish(text, reqData.HesitationMs)
	coachSpec := resolveCoachLanguage(reqData.CoachLang)

	// Stage 1: Hint first (unless user explicitly spoke in an Indian script / asked Coach), Stage 2: Native Coach + Solo Repeat
	if needsHelp {
		if reqData.HelpLevel == 0 && !wantsDirectCoach(text) {
			hintMap := map[string][2]string{
				"cafe":            {"Hint: Start politely with \"Could I have...\" and mention your drink & sugar preference.", "Hint: Don't worry about the surprise! Pick an alternative drink and ask politely."},
				"office":          {"Hint: Say your name, what you study/do, and one line about what your project solves.", "Hint: Mention one thing you built yourself and one challenge you solved."},
				"park":            {"Hint: Start with \"Excuse me, could you tell me the way to...\" and name the place.", "Hint: Confirm the directions or ask how many minutes it will take to walk."},
				"public_speaking": {"Hint: Open with a strong hook: \"Imagine if...\" or \"The problem we solve is...\"", "Hint: Acknowledge the question (\"Great question!\") and give one clear example."},
				"debate":          {"Hint: State your side clearly: \"I believe... because...\" with one reason.", "Hint: Respect the other point (\"That's fair, however...\") and add your counter."},
				"networking":      {"Hint: Greet warmly with your name, role/college, and what excites you.", "Hint: Ask them a curious follow-up question about their work!"},
			}
			pair := hintMap[reqData.SceneID]
			if pair[0] == "" {
				pair = hintMap["cafe"]
			}
			idx := 0
			if reqData.Step > 0 {
				idx = 1
			}
			return TurnResponse{
				Mode:          "hint",
				HintText:      pair[idx],
				NextHelpLevel: 1,
				NextStep:      reqData.Step,
				Engine:        "local",
			}
		}

		// HelpLevel >= 1 -> Full Native Coach + force solo repeat
		resp := localSceneTutorTemplate(reqData.SceneID, reqData.Step)
		if intro, ok := localCoachIntros[coachSpec.Code]; ok {
			resp.TutorHindi = intro
		}
		return resp
	}

	if reqData.Step == 0 {
		surprises := map[string][]string{
			"cafe": {
				"Oh! Sorry sir, our cold coffee blender just stopped working. Would you like an iced Americano or hot masala chai instead?",
				"Actually, we just ran out of regular milk — we only have almond or oat milk left. Would one of those work for you?",
				"Sure thing! By the way, our card machine is down right now — will UPI or cash be okay with you?",
			},
			"office": {
				"Interesting project! Quick curveball though: why wouldn't someone just use a normal chatbot instead of your app?",
				"Nice introduction! Suppose you only had 48 hours to improve one thing in this project — what would you fix first?",
			},
			"park": {
				"I can help! Just a heads-up though, the east park gate is closed for repairs today — do you mind taking the slightly longer side lane?",
				"Sure, go straight past the fountain! Wait — are you heading to the North entry or the ticket counter side?",
			},
			"public_speaking": {
				"Great opening! Quick audience question: how do you keep users from getting bored after day three?",
				"Strong hook! What if a user is in a super noisy bus or hostel — can they still practice?",
			},
			"debate": {
				"Good point! But let me challenge that: don't students get lazy if an AI always rescues them in Hindi?",
				"Interesting angle — yet isn't speaking to a human teacher still irreplaceable for body language?",
			},
			"networking": {
				"Oh awesome! Funny coincidence, I am hiring interns next month — what is one project you are genuinely proud of?",
				"That sounds super cool! Wait, I have to grab a coffee in two minutes — give me the 15-second version of what you're looking to learn!",
			},
		}
		pool := surprises[reqData.SceneID]
		if len(pool) == 0 {
			pool = surprises["cafe"]
		}
		twistReply := reqData.TwistPrompt
		if twistReply == "" {
			twistReply = pickVariant(reqData.SessionSeed, 0, pool)
		}
		return TurnResponse{
			Mode:           "npc",
			NpcReply:       twistReply,
			IsSurprise:     true,
			NextHelpLevel:  0,
			MustRepeatSolo: false,
			NextStep:       1,
			Engine:         "local",
		}
	}

	// Step >= 1 -> Complete + Rich Report Card
	reports := map[string]struct {
		closing string
		card    ReportCard
	}{
		"cafe": {
			closing: "Awesome, coming right up! Your order will be ready in two minutes — enjoy!",
			card: ReportCard{
				ClarityScore:    8,
				ConfidenceScore: 9,
				Strength:        "You handled a sudden menu/payment change politely without panicking.",
				ImprovementTip:  "Use softening phrases like 'Could I have...' or 'Instead, I'll take...' for even smoother tone.",
				DifficultSentences: []SavedSentence{
					{English: "Could I please get a cold coffee with less sugar?", Hindi: "Kya mujhe kam cheeni ke saath cold coffee mil sakti hai?"},
					{English: "That is totally fine, I will take an iced tea instead.", Hindi: "Koi baat nahi, main iske badle iced tea lunga."},
				},
				RealLifeTask: "Visit your nearest café or tea stall today and order your drink using one polite English sentence.",
			},
		},
		"office": {
			closing: "Great answer — you explained the 'why' clearly and stayed calm under pressure. We'll be in touch soon!",
			card: ReportCard{
				ClarityScore:    9,
				ConfidenceScore: 8,
				Strength:        "You answered an unexpected follow-up directly instead of repeating memorized lines.",
				ImprovementTip:  "Keep answers structured: 1 sentence context, 1 sentence what you built, 1 sentence impact.",
				DifficultSentences: []SavedSentence{
					{English: "I built a voice coach app to help learners speak English.", Hindi: "Maine learners ko English bolne me madad karne ke liye voice coach app banaya."},
					{English: "My main focus was keeping responses fast and natural.", Hindi: "Mera main focus jawab ko tez aur natural rakhna tha."},
				},
				RealLifeTask: "Explain your current project out loud to a friend or mirror in 30 seconds in English today.",
			},
		},
		"park": {
			closing: "You've got it! Follow that path and you'll reach in five minutes. Have a great day!",
			card: ReportCard{
				ClarityScore:    8,
				ConfidenceScore: 9,
				Strength:        "You approached a stranger politely and adapted when the route changed.",
				ImprovementTip:  "Repeat the key landmark back ('So, turn right after the gate?') to double-check directions.",
				DifficultSentences: []SavedSentence{
					{English: "Excuse me, could you tell me the way to the metro station?", Hindi: "Maaf kijiyega, kya aap metro station ka rasta bata sakte hain?"},
					{English: "Which alternate gate should I take?", Hindi: "Mujhe kaunsa doosra gate lena chahiye?"},
				},
				RealLifeTask: "Next time you are outside, ask someone a quick direction or time question politely in English.",
			},
		},
		"public_speaking": {
			closing: "Big round of applause! You owned the stage and handled that audience curveball cleanly.",
			card: ReportCard{
				ClarityScore:    9,
				ConfidenceScore: 9,
				Strength:        "You opened clearly and stayed composed when interrupted by an audience question.",
				ImprovementTip:  "Pause for 1 second before answering a tough question — it makes you sound authoritative.",
				DifficultSentences: []SavedSentence{
					{English: "Great question! Here is how we solve that in practice.", Hindi: "Bahut achha sawaal! Asal me hum ise aise solve karte hain."},
					{English: "What makes this useful is daily five-minute practice.", Hindi: "Ise useful banata hai roz 5 minute ki practice."},
				},
				RealLifeTask: "Record a 30-second voice note pitching one idea you care about in English.",
			},
		},
		"debate": {
			closing: "Sharp rebuttal! You respected the opposing view while holding your ground cleanly.",
			card: ReportCard{
				ClarityScore:    8,
				ConfidenceScore: 9,
				Strength:        "You didn't just disagree — you acknowledged the counter-point before rebutting it.",
				ImprovementTip:  "Use bridge words like 'However', 'On the other hand', or 'In practice' to sharpen contrast.",
				DifficultSentences: []SavedSentence{
					{English: "That is a fair point, however practice needs a safe space.", Hindi: "Yeh point sahi hai, lekin practice ke liye safe jagah chahiye."},
					{English: "In practice, learners hesitate more from fear than grammar.", Hindi: "Asal me learners grammar se zyada dar ki wajah se rukte hain."},
				},
				RealLifeTask: "Pick one news topic tonight and speak two points for and against it out loud in English.",
			},
		},
		"networking": {
			closing: "Loved chatting with you! Let's definitely stay connected — enjoy the rest of the meetup.",
			card: ReportCard{
				ClarityScore:    9,
				ConfidenceScore: 9,
				Strength:        "You kept the conversation two-way instead of giving one-word answers.",
				ImprovementTip:  "Always end your intro with an open question ('What are you working on?') to keep flow natural.",
				DifficultSentences: []SavedSentence{
					{English: "Nice to meet you! What kind of projects are you working on lately?", Hindi: "Milkar achha laga! Aajkal aap kis tarah ke projects par kaam kar rahe hain?"},
					{English: "I would love to stay in touch and learn from your work.", Hindi: "Main connected rehna aur aapke kaam se seekhna chahunga."},
				},
				RealLifeTask: "Say hello and strike up a 2-sentence English chat with someone new at college or work today.",
			},
		},
	}

	entry, ok := reports[reqData.SceneID]
	if !ok {
		entry = reports["cafe"]
	}

	return TurnResponse{
		Mode:          "npc",
		NpcReply:      entry.closing,
		NextHelpLevel: 0,
		NextStep:      2,
		Completed:     true,
		ReportCard:    &entry.card,
		Engine:        "local",
	}
}

func processTurnWithOptionalAudio(key string, reqData TurnRequest) (TurnResponse, int) {
	start := time.Now()
	var out TurnResponse
	costPaise := 0
	if key != "" {
		if res, err := callSarvamTurn(key, reqData); err == nil {
			out = *res
			costPaise += calcTurnBaseCostPaise(reqData)
		} else {
			log.Printf("Sarvam turn fallback (%v)", err)
			out = localFallbackTurn(reqData)
		}
	} else {
		out = localFallbackTurn(reqData)
	}
	out.Transcript = reqData.UserText

	if reqData.IncludeAudio && key != "" {
		costPaise += attachTurnSpeech(key, reqData.SceneID, reqData.CoachLang, &out)
	}
	out.LatencyMs = time.Since(start).Milliseconds()
	return out, costPaise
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

	estCost := calcTurnBaseCostPaise(reqData)
	if reqData.IncludeAudio {
		estCost += 24
	}
	if !checkSarvamBudget(w, r, estCost) {
		return
	}

	out, costPaise := processTurnWithOptionalAudio(sarvamKey(), reqData)
	if costPaise > 0 {
		debitSarvamBudget(w, r, costPaise)
	}
	writeJSON(w, http.StatusOK, out)
}

func handleVoiceTurn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := r.ParseMultipartForm(15 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart form"})
		return
	}

	var reqData TurnRequest
	payloadRaw := r.FormValue("payload")
	if payloadRaw != "" {
		if err := json.Unmarshal([]byte(payloadRaw), &reqData); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload json"})
			return
		}
	}
	reqData.IncludeAudio = true

	var audioBytes []byte
	var headerFilename, headerCT string
	if file, header, err := r.FormFile("file"); err == nil {
		defer file.Close()
		if b, readErr := io.ReadAll(file); readErr == nil {
			audioBytes = b
			headerFilename = header.Filename
			headerCT = header.Header.Get("Content-Type")
		}
	}

	estCost := calcTurnBaseCostPaise(reqData) + 24
	if len(audioBytes) > 400 {
		estCost += calcSTTCostPaise(len(audioBytes))
	}
	if !checkSarvamBudget(w, r, estCost) {
		return
	}

	key := sarvamKey()
	sttCost := 0
	transcript := strings.TrimSpace(reqData.FallbackTranscript)
	if len(audioBytes) > 400 && key != "" {
		if sttText, _, sttErr := transcribeSarvamAudio(key, audioBytes, headerFilename, headerCT); sttErr == nil {
			sttCost = calcSTTCostPaise(len(audioBytes))
			if sttText != "" {
				transcript = sttText
			}
		} else {
			log.Printf("Voice-turn STT fallback to client transcript: %v", sttErr)
		}
	}
	if strings.TrimSpace(reqData.UserText) == "" {
		reqData.UserText = transcript
	}

	out, turnCost := processTurnWithOptionalAudio(key, reqData)
	if totalCost := sttCost + turnCost; totalCost > 0 {
		debitSarvamBudget(w, r, totalCost)
	}
	writeJSON(w, http.StatusOK, out)
}

type voiceProfile struct {
	Speaker string
	Lang    string
	Pace    float64
	Pitch   float64
}

func pickVoiceProfile(role, sceneID, coachLang string) voiceProfile {
	if role == "tutor" {
		spec := resolveCoachLanguage(coachLang)
		return voiceProfile{Speaker: spec.Speaker, Lang: spec.TTSCode, Pace: 1.01, Pitch: 0.03}
	}
	switch sceneID {
	case "office":
		// Crisp & confident interviewer voice
		return voiceProfile{Speaker: "dev_en_conversational", Lang: "en-IN", Pace: 1.03, Pitch: 0.0}
	case "park":
		// Cheerful & energetic social voice
		return voiceProfile{Speaker: "sunny_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
	case "debate":
		// Strong, bold, commanding voice for debating
		return voiceProfile{Speaker: "shubh_en_ads", Lang: "en-IN", Pace: 1.03, Pitch: -0.10}
	case "networking":
		// Playful, upbeat teenage/youthful energy for networking
		return voiceProfile{Speaker: "ritu_en_reels", Lang: "en-IN", Pace: 1.07, Pitch: 0.14}
	case "public_speaking":
		// Cheerful & confident host/audience voice
		return voiceProfile{Speaker: "ishita_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.05}
	default:
		// Cheerful & warm cafe barista voice
		return voiceProfile{Speaker: "simran_en_sales", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
	}
}

func pickTTSSpeaker(role, sceneID, coachLang string) (speaker string, lang string, pace float64) {
	vp := pickVoiceProfile(role, sceneID, coachLang)
	return vp.Speaker, vp.Lang, vp.Pace
}

func synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, coachLang string) ([]byte, string, string, bool, error) {
	vp := pickVoiceProfile(role, sceneID, coachLang)
	speaker, defaultLang, pace, pitch := vp.Speaker, vp.Lang, vp.Pace, vp.Pitch
	lang := languageCode
	if lang == "" {
		lang = defaultLang
	}

	trimmed := strings.TrimSpace(text)
	cacheKey := fmt.Sprintf("%s|%s|%.2f|%s", speaker, lang, pitch, trimmed)
	if len([]rune(trimmed)) <= 180 {
		if cached, ok := getCachedTTS(cacheKey); ok {
			return cached.audio, cached.speaker, cached.lang, true, nil
		}
	}

	body, _ := json.Marshal(map[string]any{
		"text":                 text,
		"language_code":        lang,
		"model":                "bulbul:v4-flash",
		"speaker":              speaker,
		"pace":                 pace,
		"pitch":                pitch,
		"enable_preprocessing": true,
		"speech_sample_rate":   22050,
		"output_audio_codec":   "mp3",
	})

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/text-to-speech/stream", bytes.NewReader(body))
	if err != nil {
		return nil, speaker, lang, false, fmt.Errorf("request_error: %w", err)
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, speaker, lang, false, fmt.Errorf("http_error: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, speaker, lang, false, fmt.Errorf("sarvam_http_%d: %s", resp.StatusCode, string(raw))
	}
	if len(raw) == 0 {
		return nil, speaker, lang, false, fmt.Errorf("empty_audio")
	}
	if len([]rune(trimmed)) <= 180 {
		putCachedTTS(cacheKey, ttsCacheEntry{audio: raw, speaker: speaker, lang: lang})
	}
	return raw, speaker, lang, false, nil
}

func synthesizeSarvamSpeechStream(key, text, role, languageCode, sceneID, coachLang string) ([]byte, string, string, error) {
	raw, speaker, lang, _, err := synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, coachLang)
	return raw, speaker, lang, err
}

func synthesizeSarvamSpeech(key, text, role, languageCode, sceneID, coachLang string) (audioB64, speaker, lang string, cached bool, err error) {
	raw, speaker, lang, cached, err := synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, coachLang)
	if err != nil {
		return "", speaker, lang, false, err
	}
	return base64.StdEncoding.EncodeToString(raw), speaker, lang, cached, nil
}

func attachTurnSpeech(key, sceneID, coachLang string, out *TurnResponse) int {
	var text, role, lang string
	switch out.Mode {
	case "npc":
		text, role, lang = out.NpcReply, "npc", "en-IN"
	case "tutor":
		spec := resolveCoachLanguage(coachLang)
		text, role, lang = out.TutorHindi, "tutor", spec.TTSCode
	default:
		return 0
	}
	if strings.TrimSpace(text) == "" {
		return 0
	}
	audioB64, speaker, _, cached, err := synthesizeSarvamSpeech(key, text, role, lang, sceneID, coachLang)
	if err != nil {
		log.Printf("Inline turn TTS skipped (speaker=%s): %v", speaker, err)
		return 0
	}
	out.AudioBase64 = audioB64
	out.AudioFormat = "mp3"
	out.AudioMimeType = "audio/mpeg"
	out.AudioSpeaker = speaker
	out.AudioModel = "bulbul:v4-flash"
	if cached {
		return 0
	}
	return calcTTSCostPaise(text)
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
		log.Printf("Sarvam TTS fallback: SARVAM_API_KEY not configured")
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true, "reason": "missing_api_key"})
		return
	}

	coachLang := reqData.CoachLang
	if coachLang == "" && reqData.Role == "tutor" {
		coachLang = reqData.LanguageCode
	}
	speaker, defaultLang, _ := pickTTSSpeaker(reqData.Role, reqData.SceneID, coachLang)
	lang := reqData.LanguageCode
	if lang == "" {
		lang = defaultLang
	}
	cacheKey := speaker + "|" + lang + "|" + strings.TrimSpace(reqData.Text)
	if _, hit := getCachedTTS(cacheKey); !hit {
		if !checkSarvamBudget(w, r, calcTTSCostPaise(reqData.Text)) {
			return
		}
	}

	audioB64, speaker, _, cached, err := synthesizeSarvamSpeech(key, reqData.Text, reqData.Role, reqData.LanguageCode, reqData.SceneID, coachLang)
	if err != nil {
		log.Printf("Sarvam TTS fallback (speaker=%s): %v", speaker, err)
		writeJSON(w, http.StatusOK, map[string]any{"fallbackSpeech": true, "reason": err.Error()})
		return
	}
	if !cached {
		debitSarvamBudget(w, r, calcTTSCostPaise(reqData.Text))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"audioBase64": audioB64,
		"format":      "mp3",
		"mimeType":    "audio/mpeg",
		"engine":      "sarvam",
		"model":       "bulbul:v4-flash",
		"speaker":     speaker,
	})
}

func handleTTSStream(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "missing_api_key"})
		return
	}

	coachLang := reqData.CoachLang
	if coachLang == "" && reqData.Role == "tutor" {
		coachLang = reqData.LanguageCode
	}
	vp := pickVoiceProfile(reqData.Role, reqData.SceneID, coachLang)
	speaker, defaultLang, pace, pitch := vp.Speaker, vp.Lang, vp.Pace, vp.Pitch
	lang := reqData.LanguageCode
	if lang == "" {
		lang = defaultLang
	}

	estCost := calcTTSCostPaise(reqData.Text)
	if !checkSarvamBudget(w, r, estCost) {
		return
	}

	body, _ := json.Marshal(map[string]any{
		"text":                 reqData.Text,
		"language_code":        lang,
		"model":                "bulbul:v4-flash",
		"speaker":              speaker,
		"pace":                 pace,
		"pitch":                pitch,
		"enable_preprocessing": true,
		"speech_sample_rate":   22050,
		"output_audio_codec":   "mp3",
	})

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, sarvamBaseURL+"/text-to-speech/stream", bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		writeJSON(w, resp.StatusCode, map[string]string{"error": string(raw)})
		return
	}

	debitSarvamBudget(w, r, estCost)
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("X-Sarvam-Speaker", speaker)
	w.Header().Set("Cache-Control", "no-store")
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 8192)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			_, _ = w.Write(buf[:n])
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
}

func handleTranslate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var reqData TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil || strings.TrimSpace(reqData.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text is required"})
		return
	}

	target := resolveCoachLanguage(reqData.TargetLanguageCode)
	source := strings.TrimSpace(reqData.SourceLanguageCode)
	if source == "" {
		source = "en-IN"
	}
	mode := strings.TrimSpace(reqData.Mode)
	if mode == "" {
		mode = "modern-colloquial"
	}

	key := sarvamKey()
	if key == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"translatedText":     reqData.Text,
			"targetLanguageCode": target.TTSCode,
			"languageName":       target.Name,
			"engine":             "local",
		})
		return
	}

	estCost := calcTranslateCostPaise(reqData.Text)
	if !checkSarvamBudget(w, r, estCost) {
		return
	}

	body, _ := json.Marshal(map[string]any{
		"input":                reqData.Text,
		"source_language_code": source,
		"target_language_code": target.TTSCode,
		"model":                "mayura:v1",
		"mode":                 mode,
	})
	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/translate", bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		log.Printf("Sarvam Translate error (%d): %s", resp.StatusCode, string(raw))
		writeJSON(w, resp.StatusCode, map[string]string{"error": string(raw)})
		return
	}

	var parsed struct {
		TranslatedText string `json:"translated_text"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.TranslatedText == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "empty translation response"})
		return
	}

	debitSarvamBudget(w, r, estCost)
	writeJSON(w, http.StatusOK, map[string]any{
		"translatedText":     parsed.TranslatedText,
		"targetLanguageCode": target.TTSCode,
		"languageName":       target.Name,
		"model":              "mayura:v1",
		"engine":             "sarvam",
	})
}

func extractTextFromDocZip(rawZip []byte) string {
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		return ""
	}
	var mdText, fallbackText string
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 256*1024))
		rc.Close()
		txt := strings.TrimSpace(string(b))
		if txt == "" {
			continue
		}
		if strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".txt") {
			mdText += txt + "\n"
		} else if fallbackText == "" {
			fallbackText = txt
		}
	}
	if strings.TrimSpace(mdText) != "" {
		return strings.TrimSpace(mdText)
	}
	return strings.TrimSpace(fallbackText)
}

func handleDocParse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	key := sarvamKey()
	if key == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "SARVAM_API_KEY not configured"})
		return
	}

	if err := r.ParseMultipartForm(12 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart document upload"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document file is required"})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(io.LimitReader(file, 10<<20))
	if err != nil || len(fileBytes) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty document file"})
		return
	}

	const docParseCostPaise = 105 // ₹1.05 per Document AI parse + Feynman plan generation
	if !checkSarvamBudget(w, r, docParseCostPaise) {
		return
	}

	sceneID := strings.TrimSpace(r.FormValue("sceneId"))
	start := time.Now()

	// 1. Submit parse job to Sarvam Document AI (sarvam-vision-v1)
	var mpBody bytes.Buffer
	mw := multipart.NewWriter(&mpBody)
	fn := header.Filename
	if fn == "" {
		fn = "notes.pdf"
	}
	part, err := mw.CreateFormFile("file", fn)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_, _ = part.Write(fileBytes)
	_ = mw.WriteField("language", "en-IN")
	_ = mw.WriteField("output_format", "md")
	_ = mw.Close()

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/doc-ai/v1/job/parse", &mpBody)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	rawStart, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		writeJSON(w, resp.StatusCode, map[string]string{"error": string(rawStart)})
		return
	}

	var startJob struct {
		JobID string `json:"job_id"`
	}
	if err := json.Unmarshal(rawStart, &startJob); err != nil || startJob.JobID == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "missing Document AI job_id"})
		return
	}
	debitSarvamBudget(w, r, docParseCostPaise)

	// 2. Poll Document AI job status briefly
	status := "pending"
	for i := 0; i < 36; i++ {
		time.Sleep(450 * time.Millisecond)
		sReq, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/doc-ai/v1/job/%s/status", sarvamBaseURL, startJob.JobID), nil)
		sReq.Header.Set("api-subscription-key", key)
		sResp, err := httpClient.Do(sReq)
		if err != nil {
			continue
		}
		sRaw, _ := io.ReadAll(sResp.Body)
		sResp.Body.Close()
		var st struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(sRaw, &st)
		status = st.Status
		if status == "completed" || status == "partially_completed" {
			break
		}
		if status == "failed" || status == "rejected" {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Document AI job " + status})
			return
		}
	}
	if status != "completed" && status != "partially_completed" {
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "Document AI timed out: " + status})
		return
	}

	// 3. Get presigned download URL and unzip parsed markdown output in memory
	dlReq, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/doc-ai/v1/job/%s/download-url", sarvamBaseURL, startJob.JobID), nil)
	dlReq.Header.Set("api-subscription-key", key)
	dlResp, err := httpClient.Do(dlReq)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	dlRaw, _ := io.ReadAll(dlResp.Body)
	dlResp.Body.Close()
	if dlResp.StatusCode >= 300 {
		writeJSON(w, dlResp.StatusCode, map[string]string{"error": string(dlRaw)})
		return
	}
	var dlInfo struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(dlRaw, &dlInfo); err != nil || dlInfo.URL == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "missing Document AI download url"})
		return
	}

	zipResp, err := httpClient.Get(dlInfo.URL)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	rawZip, _ := io.ReadAll(io.LimitReader(zipResp.Body, 8<<20))
	zipResp.Body.Close()
	if zipResp.StatusCode >= 300 {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("download error %d", zipResp.StatusCode)})
		return
	}

	extracted := extractTextFromDocZip(rawZip)
	if len(extracted) > 2200 {
		extracted = extracted[:2200]
	}
	if strings.TrimSpace(extracted) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Could not extract readable text from document"})
		return
	}

	// 4. Turn extracted resume/notes into a Feynman Teach-to-Learn + Catch-Me-Out prompt via sarvam-105b-conversations
	roleHint := "a curious junior learner in Feynman Teach Mode"
	if sceneID == "office" {
		roleHint = "a friendly technical interviewer reviewing this candidate's uploaded resume/notes"
	}
	sys := fmt.Sprintf(`You are %s. Based ONLY on this uploaded text:
%q
Create a 2-turn spoken challenge:
1. "topicTitle": 3-5 words naming the main topic/project.
2. "openingQuestion": 1-2 short natural spoken sentences asking the learner to explain one key concept/project from their document out loud.
3. "feynmanMisconception": 1-2 short spoken sentences containing ONE deliberate subtle misconception/flaw about their document for the learner to catch and correct in Step 1.
4. "goal": short 6-10 word task label.
Return ONLY valid JSON:
{"topicTitle":"...","openingQuestion":"...","feynmanMisconception":"...","goal":"..."}`, roleHint, extracted)

	rawPlan, err := callSarvamChat(key, []map[string]string{{"role": "system", "content": sys}, {"role": "user", "content": "Generate the challenge now."}}, 260)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	var plan struct {
		TopicTitle           string `json:"topicTitle"`
		OpeningQuestion      string `json:"openingQuestion"`
		FeynmanMisconception string `json:"feynmanMisconception"`
		Goal                 string `json:"goal"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(rawPlan)), &plan); err != nil || plan.OpeningQuestion == "" {
		plan.TopicTitle = "Uploaded Notes"
		plan.OpeningQuestion = "I just skimmed your notes! Explain the core idea to me out loud in simple English."
		plan.FeynmanMisconception = "Wait — does that still hold true even if the inputs or assumptions completely change?"
		plan.Goal = "Teach your notes clearly and catch the mistake"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"extractedText":        extracted,
		"topicTitle":           plan.TopicTitle,
		"openingQuestion":      plan.OpeningQuestion,
		"feynmanMisconception": plan.FeynmanMisconception,
		"goal":                 plan.Goal,
		"engine":               "sarvam",
		"model":                "sarvam-vision-v1",
		"latencyMs":            time.Since(start).Milliseconds(),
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
	mux.HandleFunc("/api/usage", handleUsage)
	mux.HandleFunc("/api/stt", handleSTT)
	mux.HandleFunc("/api/turn", handleTurn)
	mux.HandleFunc("/api/voice-turn", handleVoiceTurn)
	mux.HandleFunc("/api/tts", handleTTS)
	mux.HandleFunc("/api/tts/stream", handleTTSStream)
	mux.HandleFunc("/api/translate", handleTranslate)
	mux.HandleFunc("/api/doc-parse", handleDocParse)
	mux.HandleFunc("/api/ws", handleRealtimeWS)

	log.Printf("Vartalaap Go server listening on :%s (sarvam=%v)", port, sarvamKey() != "")
	if err := http.ListenAndServe(":"+port, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
