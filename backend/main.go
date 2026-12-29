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
	"time"
	"unicode"
	"unicode/utf8"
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

type WordCheck struct {
	Word   string `json:"word"`
	Status string `json:"status"` // "clear" | "missed"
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
	UserName           string    `json:"userName,omitempty"`
	UserCity           string    `json:"userCity,omitempty"`
	Goal               string    `json:"goal,omitempty"`
	History            []Message `json:"history"`
	UserText           string    `json:"userText"`
	FallbackTranscript string    `json:"fallbackTranscript,omitempty"`
	HesitationMs       int       `json:"hesitationMs"`
	Step               int       `json:"step"`
	TurnCount          int       `json:"turnCount,omitempty"`
	FinishSession      bool      `json:"finishSession,omitempty"`
	HelpLevel          int       `json:"helpLevel"`       // 0 = none, 1 = hint shown, 2 = full coach shown
	MustRepeatSolo     bool      `json:"mustRepeatSolo"`  // true when user must repeat without seeing coach text
	RehearsalTarget    string    `json:"rehearsalTarget"` // non-empty when practicing word-by-word with Coach first
	RehearsalAttempts  int       `json:"rehearsalAttempts,omitempty"`
	TwistPrompt        string    `json:"twistPrompt"` // randomized surprise for this session
	SessionSeed        int64     `json:"sessionSeed"`
	IncludeAudio       bool      `json:"includeAudio,omitempty"`
	CoachLang          string    `json:"coachLang,omitempty"`  // backward-compat alias for NativeLang
	NativeLang         string    `json:"nativeLang,omitempty"` // learner's mother tongue (coach voice & language)
	TargetLang         string    `json:"targetLang,omitempty"` // language learner wants to practice speaking
	ClonedVoiceID      string    `json:"clonedVoiceId,omitempty"`
	UseVoiceClone      bool      `json:"useVoiceClone,omitempty"`
	CustomTopic        string    `json:"customTopic,omitempty"`
	LiveContext        string    `json:"liveContext,omitempty"`
	DocumentContext    string    `json:"documentContext,omitempty"`
	CleanStreak        int       `json:"cleanStreak,omitempty"` // successful in-scene replies in a row; drives scaffold fade
}

type TurnResponse struct {
	Mode              string        `json:"mode"` // "npc", "hint", "tutor", "upgrade", or "coach_praise"
	Transcript        string        `json:"transcript,omitempty"`
	NpcReply          string        `json:"npcReply,omitempty"`
	HintText          string        `json:"hintText,omitempty"`
	TutorHindi        string        `json:"tutorHindi,omitempty"`
	SuggestedEnglish  string        `json:"suggestedEnglish,omitempty"`
	WordByWord        []WordHint    `json:"wordByWord,omitempty"`
	WordStatus        []WordCheck   `json:"wordStatus,omitempty"`
	MustRepeatSolo    bool          `json:"mustRepeatSolo"`
	RehearsalActive   bool          `json:"rehearsalActive,omitempty"`
	RehearsalPassed   bool          `json:"rehearsalPassed,omitempty"`
	RehearsalOwnWords bool          `json:"rehearsalOwnWords,omitempty"`
	RehearsalTarget   string        `json:"rehearsalTarget,omitempty"`
	Quiz              *QuizQuestion `json:"quiz,omitempty"`
	VisualFlow        *VisualFlow   `json:"visualFlow,omitempty"`
	NextHelpLevel     int           `json:"nextHelpLevel"`
	IsSurprise        bool          `json:"isSurprise"`
	NextStep          int           `json:"nextStep"`
	Completed         bool          `json:"completed"`
	ReportCard        *ReportCard   `json:"reportCard,omitempty"`
	Engine            string        `json:"engine"` // "sarvam" or "local"
	ComposureScore    int           `json:"composureScore,omitempty"`
	StanceSignal      string        `json:"stanceSignal,omitempty"`
	SpeakerName       string        `json:"speakerName,omitempty"`
	SpeakerGender     string        `json:"speakerGender,omitempty"`
	SpeakerRole       string        `json:"speakerRole,omitempty"`
	AudioBase64       string        `json:"audioBase64,omitempty"`
	AudioFormat       string        `json:"audioFormat,omitempty"`
	AudioMimeType     string        `json:"audioMimeType,omitempty"`
	AudioSpeaker      string        `json:"audioSpeaker,omitempty"`
	AudioModel        string        `json:"audioModel,omitempty"`
	LatencyMs         int64         `json:"latencyMs,omitempty"`
}

type TTSRequest struct {
	Text          string `json:"text"`
	Role          string `json:"role"` // "npc", "tutor", or "clone_preview"
	LanguageCode  string `json:"languageCode"`
	SceneID       string `json:"sceneId,omitempty"`
	CoachLang     string `json:"coachLang,omitempty"`
	NativeLang    string `json:"nativeLang,omitempty"`
	TargetLang    string `json:"targetLang,omitempty"`
	SpeakerGender string `json:"speakerGender,omitempty"`
	SpeakerRole   string `json:"speakerRole,omitempty"`
	ClonedVoiceID string `json:"clonedVoiceId,omitempty"`
	UseVoiceClone bool   `json:"useVoiceClone,omitempty"`
}

type TranslateRequest struct {
	Text               string `json:"text"`
	SourceLanguageCode string `json:"sourceLanguageCode,omitempty"`
	TargetLanguageCode string `json:"targetLanguageCode"`
	Mode               string `json:"mode,omitempty"`
}

type coachLanguageSpec struct {
	Code          string
	Name          string
	TTSCode       string
	STTCode       string
	Speaker       string
	MaleSpeaker   string
	FemaleSpeaker string
}

var coachLanguages = map[string]coachLanguageSpec{
	"en-IN": {Code: "en-IN", Name: "English", TTSCode: "en-IN", STTCode: "en-IN", Speaker: "aparna_en_edtech", MaleSpeaker: "dev_en_conversational", FemaleSpeaker: "simran_en_sales"},
	"hi-IN": {Code: "hi-IN", Name: "Hindi", TTSCode: "hi-IN", STTCode: "hi-IN", Speaker: "ishita_enhi_companion", MaleSpeaker: "shubh_hi_customer", FemaleSpeaker: "aparna_hi_customer"},
	"bn-IN": {Code: "bn-IN", Name: "Bengali", TTSCode: "bn-IN", STTCode: "bn-IN", Speaker: "roopa_bn_conversational", MaleSpeaker: "arnab_bn_conversation", FemaleSpeaker: "roopa_bn_conversational"},
	"ta-IN": {Code: "ta-IN", Name: "Tamil", TTSCode: "ta-IN", STTCode: "ta-IN", Speaker: "nila_ta_customer", MaleSpeaker: "aravind_ta_ads", FemaleSpeaker: "nila_ta_customer"},
	"te-IN": {Code: "te-IN", Name: "Telugu", TTSCode: "te-IN", STTCode: "te-IN", Speaker: "kavitha_te_conversation", MaleSpeaker: "tarun_te_narration", FemaleSpeaker: "kavitha_te_conversation"},
	"mr-IN": {Code: "mr-IN", Name: "Marathi", TTSCode: "mr-IN", STTCode: "mr-IN", Speaker: "ishita_mr_conversational", MaleSpeaker: "nilesh_mr_conversation", FemaleSpeaker: "ishita_mr_conversational"},
	"gu-IN": {Code: "gu-IN", Name: "Gujarati", TTSCode: "gu-IN", STTCode: "gu-IN", Speaker: "pooja_gu_conversational", MaleSpeaker: "bhavik_gu_conversation", FemaleSpeaker: "pooja_gu_conversational"},
	"kn-IN": {Code: "kn-IN", Name: "Kannada", TTSCode: "kn-IN", STTCode: "kn-IN", Speaker: "chaitra_kn_conversation", MaleSpeaker: "chetan_kn_conversation", FemaleSpeaker: "chaitra_kn_conversation"},
	"ml-IN": {Code: "ml-IN", Name: "Malayalam", TTSCode: "ml-IN", STTCode: "ml-IN", Speaker: "anagha_ml_companion", MaleSpeaker: "midhun_ml_companion", FemaleSpeaker: "anagha_ml_companion"},
	"pa-IN": {Code: "pa-IN", Name: "Punjabi", TTSCode: "pa-IN", STTCode: "pa-IN", Speaker: "anand_pa_conversation", MaleSpeaker: "anand_pa_conversation", FemaleSpeaker: "harpreet_pa_narration"},
	"od-IN": {Code: "od-IN", Name: "Odia", TTSCode: "od-IN", STTCode: "or-IN", Speaker: "rashmita_or_companion", MaleSpeaker: "debasish_or_narration", FemaleSpeaker: "rashmita_or_companion"},
}

func resolveLanguage(code, defaultCode string) coachLanguageSpec {
	c := strings.TrimSpace(code)
	if spec, ok := coachLanguages[c]; ok {
		return spec
	}
	if spec, ok := coachLanguages[defaultCode]; ok {
		return spec
	}
	return coachLanguages["hi-IN"]
}

func resolveCoachLanguage(code string) coachLanguageSpec {
	return resolveLanguage(code, "hi-IN")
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

func checkPrismFluency(key, sceneID, nativeName, targetName, priorUserLine, userText string, hesitationMs int) prismResult {
	stateStr := fmt.Sprintf("Scene: %s. LearnerTargetLanguage: %s. LearnerMotherTongue: %s. HesitationMs: %d.", sceneID, targetName, nativeName, hesitationMs)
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
				"instructions": fmt.Sprintf("Did the learner switch back into %s instead of practicing %s, ask the coach for help, freeze/stutter, or fail to give an intelligible %s reply? (Single-word direct answers in %s like Yes, Sure, UPI, Agreed, Coffee are VALID and fluent — only mark true if frozen or wrong language.)", nativeName, targetName, targetName, targetName),
			},
			"quality": map[string]any{
				"type":         "choice",
				"instructions": fmt.Sprintf("Classify the spoken %s attempt.", targetName),
				"criteria": map[string]string{
					"fluent":   fmt.Sprintf("Clear natural %s response (even brief 1-2 words if appropriate)", targetName),
					"hinglish": fmt.Sprintf("Switched to %s or asked coach for help", nativeName),
					"stutter":  "Frozen, filler sound (uh/umm), or incomplete stutter",
					"unclear":  "Wrong language, off-topic, or unintelligible attempt",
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
					"needs_rescue":   "Froze, stalled, or switched away from the target language",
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
		return "Deliver a memorable speech and handle live audience Q&A"
	case "debate":
		return "Defend your stand and counter multi-speaker rebuttals"
	case "learn_skill":
		return "Understand a concept through playful Desi analogies and explain it back"
	case "lang_path":
		return "Learn and speak the target language step by step in real-life scenarios"
	case "networking":
		return "Introduce yourself naturally and keep a 2-way chat going"
	default:
		return "Order what you want politely and adapt naturally"
	}
}

func sceneBrief(sceneID, userName, userCity, goal, twist, targetLangName, nativeLangName, customTopic, liveContext string) string {
	topicClause := ""
	if strings.TrimSpace(customTopic) != "" {
		topicClause = fmt.Sprintf(" Active topic/skill: %q.", customTopic)
	}
	learnerName := strings.TrimSpace(userName)
	if learnerName == "" {
		learnerName = "friend"
	}
	cityName := strings.TrimSpace(userCity)
	if cityName == "" {
		cityName = "Jaipur"
	}
	nameClause := fmt.Sprintf(" Learner's name: %q (address them warmly by name naturally where appropriate).", learnerName)
	liveClause := ""
	if strings.TrimSpace(liveContext) != "" {
		liveClause = fmt.Sprintf(" Real-world live facts (Wikipedia/Google News) to weave in naturally:\n%s\n", liveContext)
	}
	langRule := fmt.Sprintf("ALWAYS speak as the character strictly in natural %s (using native script for %s).", targetLangName, targetLangName)

	switch sceneID {
	case "office":
		return fmt.Sprintf("You are Dev, a crisp technical interviewer at an IT office in %s.%s%s %s Goal: %q. Keep the interview conversational over several turns. Naturally introduce a wrinkle/follow-up like %q once appropriate.%s", cityName, nameClause, topicClause, langRule, goal, twist, liveClause)
	case "park":
		return fmt.Sprintf("You are Sunny, a cheerful local sitting in %s City Park.%s%s %s Goal: %q. Keep dialogue warm and natural across several turns, gently weaving in a real-world wrinkle like %q.%s", cityName, nameClause, topicClause, langRule, goal, twist, liveClause)
	case "public_speaking":
		return fmt.Sprintf("You run an energetic live auditorium stage where %s is speaking on %q.%s%s Ask realistic audience Q&A questions grounded directly in what they just pitched and in the live facts. Challenge thoughtfully across multiple turns instead of ending quickly.", learnerName, customTopic, liveClause, langRule)
	case "debate":
		return fmt.Sprintf("You are moderating and debating inside a sharp multi-voice Debate Arena with %s on %q.%s%s Challenge weak assumptions, test consistency across turns, and push politely in %s.", learnerName, customTopic, liveClause, langRule, targetLangName)
	case "learn_skill":
		return fmt.Sprintf("You are Golu, a funny kid-to-kid buddy teaching %q to %s.%s Explain in %s with ONE everyday Indian analogy. Two short sentences maximum. Never ask \"did you understand?\". Always end with a concrete twist question they must answer in their own words.", customTopic, learnerName, liveClause, nativeLangName)
	case "lang_path":
		return fmt.Sprintf("You are Meera, a practical %s speaking coach for %s in %s. Mother tongue: %s. Level: %q. Never lecture grammar. Two short sentences. If their line was broken, give ONE upgrade (\"say X instead of Y\") and ask them to say X. If it was clean, move the real-life scene one step.", targetLangName, learnerName, cityName, nativeLangName, firstNonEmpty(customTopic, goal))
	case "networking":
		return fmt.Sprintf("You are Ritu, an upbeat young builder at a tech networking meetup in %s chatting with %s.%s %s Chat naturally across several turns about %q.%s", cityName, learnerName, topicClause, langRule, goal, liveClause)
	default:
		return fmt.Sprintf("You are Simran, a cheerful barista at Chai & Café in %s chatting with %s.%s %s Goal: %q. Respond directly to whatever the customer actually orders or asks, and keep natural café banter going before wrapping up.%s", cityName, learnerName, topicClause, langRule, goal, liveClause)
	}
}

func pickTurnPersona(sceneID string, turnCount int) (name, gender, role string) {
	switch sceneID {
	case "debate":
		switch turnCount % 3 {
		case 0:
			return "Rohan · Sharp Challenger", "male", "opponent_1"
		case 1:
			return "Meera · Counter-Debater", "female", "opponent_2"
		default:
			return "Ananya · Moderator", "female", "moderator"
		}
	case "public_speaking":
		switch turnCount % 3 {
		case 1:
			return "Arjun · Audience Q", "male", "audience_q"
		case 2:
			return "Priya · Audience Q", "female", "audience_q"
		default:
			return "Ishita · Stage Host", "female", "moderator"
		}
	case "learn_skill":
		if turnCount%2 == 1 {
			return "Chutki · Study Buddy", "female", "desi_tutor"
		}
		return "Golu · Kid Tutor", "male", "desi_tutor"
	case "office":
		return "Dev · Interviewer", "male", "npc"
	case "park":
		return "Sunny · Park Local", "male", "npc"
	case "networking":
		return "Ritu · Meetup Peer", "female", "npc"
	default:
		return "Simran · Barista", "female", "npc"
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

func wantsDirectCoachForLanguage(text string, targetSpec coachLanguageSpec) bool {
	if targetSpec.Code == "en-IN" && containsNonLatinIndianScript(text) {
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

func wantsDirectCoach(text string) bool {
	return wantsDirectCoachForLanguage(text, coachLanguages["en-IN"])
}

var fillerSingleWords = map[string]bool{
	"uh": true, "uhh": true, "umm": true, "ummm": true, "er": true, "hmm": true, "hmmm": true, "ah": true,
}

func isStuckForLanguage(text string, hesitationMs int, nativeSpec, targetSpec coachLanguageSpec, sceneID string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || hesitationMs > 2500 {
		return true
	}
	if wantsDirectCoachForLanguage(trimmed, targetSpec) {
		return sceneID != "learn_skill" && sceneID != "lang_path" // In learn_skill and guided lang_path, bilingual interaction is expected
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 1 {
		tok := strings.Trim(strings.ToLower(fields[0]), ".,!?\"'")
		if fillerSingleWords[tok] || len(tok) == 0 {
			return true
		}
		// Valid single-word target replies like "Yes", "Sure", "UPI", "Agreed", "Espresso" advance conversation cleanly!
	}
	if sceneID != "learn_skill" && sceneID != "lang_path" && containsNonLatinIndianScript(trimmed) && targetSpec.Code == "en-IN" {
		return true
	}
	if sceneID != "learn_skill" && targetSpec.Code == "en-IN" && containsWholeToken(trimmed, hinglishKeywords, hinglishPhrases) {
		return true
	}
	return false
}

func isStuckOrHinglish(text string, hesitationMs int) bool {
	return isStuckForLanguage(text, hesitationMs, coachLanguages["hi-IN"], coachLanguages["en-IN"], "")
}

var rambleFillers = map[string]bool{
	"uh": true, "uhh": true, "um": true, "umm": true, "ummm": true, "er": true, "ah": true,
	"hmm": true, "hmmm": true, "like": true, "basically": true, "actually": true,
	"matlab": true, "yaar": true, "toh": true, "waise": true, "kinda": true, "sorta": true,
}

func normalizeSpeechToken(word string) string {
	return strings.Trim(strings.ToLower(word), ".,!?;:\"'")
}

// isRambling is a local, instant check so a long or filler-heavy turn can pull the coach
// in without waiting for a second model call.
func isRambling(text string) bool {
	raw := strings.Fields(strings.TrimSpace(text))
	if len(raw) == 0 {
		return false
	}
	fillers := 0
	for _, w := range raw {
		if rambleFillers[normalizeSpeechToken(w)] {
			fillers++
		}
	}
	lower := strings.ToLower(text)
	if strings.Contains(lower, "you know") {
		fillers += 2
	}
	if strings.Contains(lower, "i mean") {
		fillers++
	}
	if len(raw) >= 46 {
		return true
	}
	if fillers >= 3 {
		return true
	}
	return fillers >= 2 && len(raw) >= 22
}

var grammarPronouns = map[string]bool{
	"i": true, "you": true, "we": true, "they": true, "he": true, "she": true,
}

var grammarIngVerbs = map[string]bool{
	"doing": true, "going": true, "coming": true, "paying": true, "working": true,
	"studying": true, "building": true, "trying": true, "saying": true, "making": true,
	"taking": true, "ordering": true, "waiting": true, "getting": true, "looking": true,
	"feeling": true, "staying": true, "living": true, "using": true, "sending": true,
	"asking": true, "telling": true, "giving": true, "buying": true,
}

var grammarAuxAmIs = map[string]bool{
	"am": true, "is": true,
}

var grammarBareVerbs = map[string]bool{
	"go": true, "went": true, "come": true, "came": true, "did": true, "build": true,
	"built": true, "make": true, "made": true, "order": true, "asked": true,
	"tell": true, "told": true, "say": true, "said": true, "take": true, "took": true,
	"give": true, "gave": true, "eat": true, "ate": true, "drink": true, "drank": true,
}

var grammarWantVerbs = map[string]bool{
	"ask": true, "go": true, "order": true, "say": true, "tell": true, "speak": true,
	"pay": true, "know": true, "learn": true, "take": true, "get": true, "buy": true,
	"make": true, "explain": true, "drink": true, "eat": true, "find": true, "see": true,
}

// needsGrammarUpgrade deterministically catches unmistakable broken target-language grammar slips
// (e.g. "okok i doing upi", "yesterday i am go", "i want ask") in <1ms without blocking valid short replies.
func needsGrammarUpgrade(text string, targetLang coachLanguageSpec, sceneID string) bool {
	if targetLang.Code != "en-IN" || sceneID == "learn_skill" {
		return false
	}
	words := tokenizeWordsLower(text)
	if len(words) < 3 {
		return false
	}
	for i := 0; i < len(words)-1; i++ {
		w, next := words[i], words[i+1]
		if w == "okok" {
			return true
		}
		if w == "ok" && next == "ok" && len(words) >= 4 {
			return true
		}
		if grammarPronouns[w] && grammarIngVerbs[next] {
			if i == 0 || (words[i-1] != "am" && words[i-1] != "are" && words[i-1] != "is" && words[i-1] != "was" && words[i-1] != "were") {
				return true
			}
		}
		if grammarAuxAmIs[w] && grammarBareVerbs[next] {
			if i == 0 || words[i-1] != "i" || next != "good" {
				return true
			}
		}
		if w == "want" && grammarWantVerbs[next] {
			return true
		}
		if (w == "he" || w == "she") && (next == "don't" || next == "dont" || (next == "don" && i+2 < len(words) && words[i+2] == "t")) {
			return true
		}
		if (w == "didnt" || w == "didn't") && (next == "went" || next == "came" || next == "did" || next == "made" || next == "took" || next == "gave" || next == "ate") {
			return true
		}
		if w == "more" && (next == "better" || next == "easier" || next == "faster") {
			return true
		}
	}
	return false
}

func isVagueLearnAnswer(text string) bool {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(text)))
	if len(fields) == 0 || len(fields) > 4 {
		return false
	}
	joined := strings.Join(fields, " ")
	vague := []string{
		"idk", "i don't know", "i dont know", "no idea", "nahi pata", "nahi samajh",
		"samajh nahi", "pata nahi", "ok", "okay", "haan", "hmm", "kya",
	}
	for _, v := range vague {
		if joined == v {
			return true
		}
	}
	return false
}

func tightenRamble(text string, maxWords int) string {
	cleaned := strings.NewReplacer("you know", " ", "You know", " ", "i mean", " ", "I mean", " ").Replace(text)
	var kept []string
	for _, w := range strings.Fields(cleaned) {
		if rambleFillers[normalizeSpeechToken(w)] {
			continue
		}
		kept = append(kept, strings.Trim(w, "\"'"))
		if len(kept) >= maxWords {
			break
		}
	}
	if len(kept) == 0 {
		return "Let me say that once, clearly."
	}
	return strings.Join(kept, " ")
}

func clampSpoken(text string, maxSentences, maxWords int) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return text
	}
	var sentences []string
	var b strings.Builder
	for _, r := range text {
		b.WriteRune(r)
		if r == '.' || r == '!' || r == '?' || r == '।' {
			sentences = append(sentences, strings.TrimSpace(b.String()))
			b.Reset()
			if len(sentences) >= maxSentences {
				break
			}
		}
	}
	if b.Len() > 0 && len(sentences) < maxSentences {
		sentences = append(sentences, strings.TrimSpace(b.String()))
	}
	out := strings.TrimSpace(strings.Join(sentences, " "))
	if out == "" {
		out = text
	}
	words := strings.Fields(out)
	if maxWords > 0 && len(words) > maxWords {
		out = strings.Join(words[:maxWords], " ")
	}
	return strings.TrimSpace(out)
}

func recallWeakness(history []Message, nativeLang, targetLang coachLanguageSpec, sceneID string) string {
	seenUser := 0
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role != "user" {
			continue
		}
		txt := strings.TrimSpace(history[i].Text)
		if txt == "" {
			continue
		}
		seenUser++
		if seenUser == 1 {
			continue // current turn is already the thing we are answering
		}
		if isRambling(txt) || isStuckForLanguage(txt, 0, nativeLang, targetLang, sceneID) {
			if len(txt) > 180 {
				txt = txt[:180]
			}
			return txt
		}
	}
	return ""
}

func extractJSONObject(raw string) string {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}

type tutorJSONShape struct {
	TutorHindi       string     `json:"tutorHindi"`
	SuggestedEnglish string     `json:"suggestedEnglish"`
	WordByWord       []WordHint `json:"wordByWord"`
}

// salvageTutorJSON recovers complete fields if an LLM JSON response hits a token limit inside wordByWord.
func salvageTutorJSON(raw string) (tutorJSONShape, bool) {
	var out tutorJSONShape
	clean := extractJSONObject(raw)
	if json.Unmarshal([]byte(clean), &out) == nil && strings.TrimSpace(out.SuggestedEnglish) != "" {
		return out, true
	}
	extractStr := func(field string) string {
		marker := `"` + field + `"`
		idx := strings.Index(clean, marker)
		if idx < 0 {
			return ""
		}
		rest := clean[idx+len(marker):]
		colon := strings.IndexByte(rest, ':')
		if colon < 0 {
			return ""
		}
		rest = strings.TrimLeft(rest[colon+1:], " \t\r\n")
		if len(rest) == 0 || rest[0] != '"' {
			return ""
		}
		var b strings.Builder
		escaped := false
		b.WriteByte('"')
		for i := 1; i < len(rest); i++ {
			c := rest[i]
			b.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				var s string
				if json.Unmarshal([]byte(b.String()), &s) == nil {
					return s
				}
				return ""
			}
		}
		return ""
	}
	out.SuggestedEnglish = strings.TrimSpace(extractStr("suggestedEnglish"))
	out.TutorHindi = strings.TrimSpace(extractStr("tutorHindi"))
	if out.SuggestedEnglish == "" || out.TutorHindi == "" {
		return tutorJSONShape{}, false
	}
	if wbIdx := strings.Index(clean, `"wordByWord"`); wbIdx >= 0 {
		arrPart := clean[wbIdx:]
		if openArr := strings.IndexByte(arrPart, '['); openArr >= 0 {
			arrBody := arrPart[openArr:]
			for len(arrBody) > 2 {
				lastBrace := strings.LastIndexByte(arrBody, '}')
				if lastBrace < 0 {
					break
				}
				candidate := arrBody[:lastBrace+1] + "]"
				var hints []WordHint
				if json.Unmarshal([]byte(candidate), &hints) == nil {
					out.WordByWord = hints
					break
				}
				arrBody = arrBody[:lastBrace]
			}
		}
	}
	return out, true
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

func runSarvamHint(key, ctxLabel, goal, lastNpc, userPrompt string, step int, coachLang, targetLang coachLanguageSpec) (*TurnResponse, error) {
	langInstruction := fmt.Sprintf("natural spoken %s written strictly in %s native script (never reply in another script if %s was requested)", coachLang.Name, coachLang.Name, coachLang.Name)
	if coachLang.Code == "hi-IN" {
		langInstruction = "warm natural Hindi using Devanagari script for Hindi words and Latin script for technical words"
	} else if coachLang.Code == "en-IN" {
		langInstruction = "clear friendly English"
	}
	stepGuidance := fmt.Sprintf("The learner's exact mission/task right now is: %q (Target language: %s). Your hint MUST point them directly toward replying in %s with ONLY 2-3 starter keywords (do NOT spoil the whole sentence).", goal, targetLang.Name, targetLang.Name)
	if step > 0 {
		stepGuidance = fmt.Sprintf("Scaffold-Fade Step %d: The learner's original task was %q, and the other person just asked: %q. Give ONLY 2-3 starter keywords/anchors in %s so their brain constructs the sentence solo.", step, goal, lastNpc, targetLang.Name)
	}
	sys := fmt.Sprintf(`You are a friendly human speaking tutor helping a learner practice %s in %s.
The other person just said: %q.
%s
The learner hesitated or asked for a quick clue: %q.
Give ONE short, warm, spoken hint in %s giving 2 simple starter phrases in quotes they can choose from right away without reading a lecture.
Return ONLY valid JSON: {"hintText": "..."}`, ctxLabel, targetLang.Name, lastNpc, stepGuidance, userPrompt, langInstruction)
	fullMsgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": userPrompt},
	}

	rawContent, err := callSarvamChat(key, fullMsgs, 320)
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

func runSarvamTutor(key, userName, ctxLabel, goal, lastNpc, userPrompt string, step int, coachLang, targetLang coachLanguageSpec) (*TurnResponse, error) {
	learner := strings.TrimSpace(userName)
	if learner == "" {
		learner = "friend"
	}
	styleRule := fmt.Sprintf("Write tutorHindi STRICTLY in natural spoken %s using %s native script (NEVER Hindi unless %s is Hindi) so text-to-speech pronounces it natively! Warmly explain to %s in 2 short sentences: what the other person asked, what they should say, and invite them to practice word-by-word with you first.", coachLang.Name, coachLang.Name, coachLang.Name, learner)
	if coachLang.Code == "hi-IN" {
		styleRule = fmt.Sprintf(`Write tutorHindi in warm, human conversational Hindi using Devanagari script for Hindi words and Latin script for target words (e.g. "सुनो %s, उन्होंने पूछा कि आप क्या order करना चाहेंगे। आपको यह जवाब देना है — पहले मेरे साथ बोलकर practice करो:") so speech synthesis sounds like a real human tutor.`, learner)
	} else if coachLang.Code == "en-IN" {
		styleRule = fmt.Sprintf(`Write tutorHindi in warm spoken English ("Listen %s, they just asked... You should answer like this—let's practice it together step by step first:")`, learner)
	}
	taskRule := fmt.Sprintf("CRITICAL TASK RULE: The learner's EXACT required task is: %q. Your suggestedEnglish MUST be a natural reply in %s accomplishing THAT exact task.", goal, targetLang.Name)
	if step > 0 {
		taskRule = fmt.Sprintf("CRITICAL FOLLOW-UP RULE: The learner's mission is %q, and the other person just said: %q. Your suggestedEnglish MUST reply directly and naturally in %s to THAT exact line!", goal, lastNpc, targetLang.Name)
	}
	sys := fmt.Sprintf(`You are a warm, encouraging real-life %s-speaking human Coach helping %s practice %s in %s.
The other person just asked: %q.
%s
The learner froze, asked what was said, or switched back to %s: %q.
HUMAN COACH BEHAVIOR:
1. Address %s warmly by name.
2. Summarize in 1-2 short conversational sentences (MAX 45 words total in tutorHindi!) what the other person asked AND what the right answer should be — NEVER copy long paragraphs verbatim!
3. Keep any %s words inside double quotes in original %s script (NEVER transliterate target words into %s script) so speech synthesis and visuals keep the target phrase crystal clear.
4. Give ONE concise natural reply (suggestedEnglish, MAX 18 words) in %s (%s script) broken into 3-4 easy word-by-word chunks, and invite %s to practice it WITH YOU first!
%s
Return ONLY valid JSON:
{"tutorHindi": "...", "suggestedEnglish": "...", "wordByWord": [{"phrase": "...", "meaning": "..."}]}`, coachLang.Name, learner, ctxLabel, targetLang.Name, lastNpc, taskRule, coachLang.Name, userPrompt, learner, targetLang.Name, targetLang.Name, coachLang.Name, targetLang.Name, targetLang.Name, learner, styleRule)
	fullMsgs := []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": userPrompt},
	}

	rawContent, err := callSarvamChat(key, fullMsgs, 900)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		TutorHindi       string     `json:"tutorHindi"`
		SuggestedEnglish string     `json:"suggestedEnglish"`
		WordByWord       []WordHint `json:"wordByWord"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); err != nil || parsed.SuggestedEnglish == "" {
		salvaged, ok := salvageTutorJSON(rawContent)
		if !ok {
			return nil, fmt.Errorf("invalid tutor json: %s", rawContent)
		}
		parsed = salvaged
	}
	return &TurnResponse{
		Mode:             "tutor",
		TutorHindi:       parsed.TutorHindi,
		SuggestedEnglish: parsed.SuggestedEnglish,
		WordByWord:       parsed.WordByWord,
		MustRepeatSolo:   false,
		RehearsalActive:  true,
		RehearsalPassed:  false,
		RehearsalTarget:  parsed.SuggestedEnglish,
		NextHelpLevel:    1, // next freeze fades to keywords only
		NextStep:         step,
		SpeakerName:      "Coach",
		SpeakerGender:    "female",
		SpeakerRole:      "tutor",
		Engine:           "sarvam",
	}, nil
}

func tokenizeWordsLower(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && (r < 0x0900 || r > 0x0D7F)
	})
}

func isIndicIndependentVowel(r rune) bool {
	// Independent vowels live in offset +0x05..+0x14 within each 128-codepoint Indic block (0x0900..0x0D7F)
	if r < 0x0900 || r > 0x0D7F {
		return false
	}
	off := (r - 0x0900) % 0x80
	return off >= 0x05 && off <= 0x14
}

func consonantSkeleton(word string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(word)) {
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || isIndicIndependentVowel(r) {
			continue
		}
		switch r {
		case 'a', 'e', 'i', 'o', 'u':
		default:
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return strings.ToLower(strings.TrimSpace(word))
	}
	return b.String()
}

func isFuzzyWordMatch(target, spoken string) bool {
	if target == spoken {
		return true
	}
	tRunes := utf8.RuneCountInString(target)
	sRunes := utf8.RuneCountInString(spoken)
	hasNonASCII := len(target) != tRunes || len(spoken) != sRunes
	minLen := 5
	if hasNonASCII {
		minLen = 2
	}
	if tRunes >= minLen && sRunes >= minLen && consonantSkeleton(target) == consonantSkeleton(spoken) {
		return true
	}
	return false
}

func evaluatePhraseDetailed(target, spoken string) (ratio float64, missing []string, checks []WordCheck) {
	tWords := tokenizeWordsLower(target)
	sWords := tokenizeWordsLower(spoken)
	if len(tWords) == 0 {
		return 1.0, nil, nil
	}
	if len(sWords) == 0 {
		for _, w := range tWords {
			checks = append(checks, WordCheck{Word: w, Status: "missed"})
		}
		return 0.0, tWords, checks
	}
	matched := 0
	for _, tw := range tWords {
		hit := false
		for _, sw := range sWords {
			if isFuzzyWordMatch(tw, sw) {
				hit = true
				break
			}
		}
		if hit {
			matched++
			checks = append(checks, WordCheck{Word: tw, Status: "clear"})
		} else {
			checks = append(checks, WordCheck{Word: tw, Status: "missed"})
			if len(tw) >= 3 {
				missing = append(missing, tw)
			}
		}
	}
	return float64(matched) / float64(len(tWords)), missing, checks
}

func evaluatePhraseOverlap(target, spoken string) (ratio float64, missing []string) {
	r, m, _ := evaluatePhraseDetailed(target, spoken)
	return r, m
}

func localCoachRehearsal(userName, targetPhrase, spokenAttempt string, step, attempts int, coachLang, targetLang coachLanguageSpec) TurnResponse {
	learner := strings.TrimSpace(userName)
	if learner == "" {
		learner = "friend"
	}
	ratio, missing, wordChecks := evaluatePhraseDetailed(targetPhrase, spokenAttempt)
	spokenNonEmpty := strings.TrimSpace(spokenAttempt) != ""
	ownWords := ratio >= 0.45 && ratio < 0.72 && len(tokenizeWordsLower(spokenAttempt)) >= 4

	if (ratio >= 0.62 && spokenNonEmpty) || (attempts >= 2 && spokenNonEmpty) {
		praise := fmt.Sprintf("Saaf bola, %s. Ab bina padhe seedha unko khud se bolo.", learner)
		if attempts >= 2 && ratio < 0.62 {
			praise = fmt.Sprintf("Theek hai %s, ab apne shabdon me seedha unko bolo.", learner)
		} else if ownWords {
			praise = fmt.Sprintf("Bilkul, %s — yeh tumhare apne shabd hain. Ab seedha unko bolo.", learner)
		}
		if coachLang.Code == "en-IN" {
			praise = fmt.Sprintf("Clean line, %s. Now say it once to them, in your own voice.", learner)
			if attempts >= 2 && ratio < 0.62 {
				praise = fmt.Sprintf("We'll leave that line, %s. Say your reply directly, in your own words.", learner)
			} else if ownWords {
				praise = fmt.Sprintf("That was your own wording, %s. Now tell them directly.", learner)
			}
		}
		return TurnResponse{
			Mode:              "coach_praise",
			TutorHindi:        praise,
			SuggestedEnglish:  targetPhrase,
			WordStatus:        wordChecks,
			MustRepeatSolo:    true,
			RehearsalActive:   false,
			RehearsalPassed:   true,
			RehearsalOwnWords: ownWords,
			NextHelpLevel:     0,
			NextStep:          step,
			SpeakerName:       "Coach",
			SpeakerGender:     "female",
			SpeakerRole:       "tutor",
			Engine:            "local",
		}
	}

	fixHint := fmt.Sprintf("Arre %s, thoda sa miss ho gaya — try repeating cleanly: %q", learner, targetPhrase)
	if len(missing) > 0 && coachLang.Code == "hi-IN" {
		fixHint = fmt.Sprintf("Arre %s, aapne %q miss kar diya! Chalo phir se try karo: %q", learner, strings.Join(missing[:minInt(3, len(missing))], " "), targetPhrase)
	} else if coachLang.Code == "en-IN" && len(missing) > 0 {
		fixHint = fmt.Sprintf("Almost there, %s! Watch %q and try repeating with me once more.", learner, strings.Join(missing[:minInt(3, len(missing))], " "))
	}
	return TurnResponse{
		Mode:             "tutor",
		TutorHindi:       fixHint,
		SuggestedEnglish: targetPhrase,
		WordStatus:       wordChecks,
		MustRepeatSolo:   false,
		RehearsalActive:  true,
		RehearsalPassed:  false,
		RehearsalTarget:  targetPhrase,
		NextHelpLevel:    2,
		NextStep:         step,
		SpeakerName:      "Coach",
		SpeakerGender:    "female",
		SpeakerRole:      "tutor",
		Engine:           "local",
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func runSarvamCoachRehearsal(key, userName, targetPhrase, spokenAttempt string, step, attempts int, coachLang, targetLang coachLanguageSpec) (*TurnResponse, error) {
	learner := strings.TrimSpace(userName)
	if learner == "" {
		learner = "friend"
	}
	ratio, missing, wordChecks := evaluatePhraseDetailed(targetPhrase, spokenAttempt)

	// Cap rehearsal at 2 retries so learners never feel trapped on a single phrase
	if attempts >= 2 && strings.TrimSpace(spokenAttempt) != "" {
		fb := localCoachRehearsal(userName, targetPhrase, spokenAttempt, step, attempts, coachLang, targetLang)
		fb.Engine = "sarvam"
		return &fb, nil
	}

	scriptStyle := fmt.Sprintf("Write coachReply strictly in natural spoken %s (%s script), keeping any %s target words inside double quotes in original script.", coachLang.Name, coachLang.Name, targetLang.Name)
	if coachLang.Code == "hi-IN" {
		scriptStyle = "Write coachReply in warm spoken Hindi (Devanagari for Hindi words, Latin double-quoted for English words so TTS pronounces clearly)."
	} else if coachLang.Code == "en-IN" {
		scriptStyle = "Write coachReply in warm, encouraging spoken English."
	}

	sys := fmt.Sprintf(`You are a warm, human %s-speaking Tutor practicing a phrase word-by-word with %s before they reply to the NPC.
Target phrase they were practicing (%s): %q
What %s just spoke aloud: %q
Lexical overlap estimate (with STT vowel tolerance): %.2f (possibly missed words: %v).
Decide honestly:
- Accept natural paraphrasing! If %s expressed the SAME meaning cleanly in valid %s using their OWN words, set "passed": true and "ownWords": true.
- If PASSED ("passed": true): Use their name. Do NOT say "great job" or "perfect" unless every important word was actually there. Tell them to say it once to the other person without reading. Do NOT quote the full target phrase inside coachReply.
- If NOT PASSED ("passed": false): Name only ONE missed or wrong word in quotes and ask them to say the line once more. No grammar lecture.
%s
Return ONLY valid JSON: {"passed": true, "ownWords": false, "coachReply": "..."}`, coachLang.Name, learner, targetLang.Name, targetPhrase, learner, spokenAttempt, ratio, missing, learner, targetLang.Name, scriptStyle)

	raw, err := callSarvamChat(key, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": spokenAttempt},
	}, 360)
	if err != nil {
		fb := localCoachRehearsal(userName, targetPhrase, spokenAttempt, step, attempts, coachLang, targetLang)
		return &fb, nil
	}

	var parsed struct {
		Passed     bool   `json:"passed"`
		OwnWords   bool   `json:"ownWords"`
		CoachReply string `json:"coachReply"`
	}
	if json.Unmarshal([]byte(extractJSONObject(raw)), &parsed) != nil || strings.TrimSpace(parsed.CoachReply) == "" {
		fb := localCoachRehearsal(userName, targetPhrase, spokenAttempt, step, attempts, coachLang, targetLang)
		return &fb, nil
	}

	if parsed.Passed {
		return &TurnResponse{
			Mode:              "coach_praise",
			TutorHindi:        parsed.CoachReply,
			SuggestedEnglish:  targetPhrase,
			WordStatus:        wordChecks,
			MustRepeatSolo:    true,
			RehearsalActive:   false,
			RehearsalPassed:   true,
			RehearsalOwnWords: parsed.OwnWords,
			NextHelpLevel:     0,
			NextStep:          step,
			ComposureScore:    88,
			StanceSignal:      "composed",
			SpeakerName:       "Coach",
			SpeakerGender:     "female",
			SpeakerRole:       "tutor",
			Engine:            "sarvam",
		}, nil
	}

	return &TurnResponse{
		Mode:             "tutor",
		TutorHindi:       parsed.CoachReply,
		SuggestedEnglish: targetPhrase,
		WordStatus:       wordChecks,
		MustRepeatSolo:   false,
		RehearsalActive:  true,
		RehearsalPassed:  false,
		RehearsalTarget:  targetPhrase,
		NextHelpLevel:    2,
		NextStep:         step,
		ComposureScore:   60,
		StanceSignal:     "needs_rescue",
		SpeakerName:      "Coach",
		SpeakerGender:    "female",
		SpeakerRole:      "tutor",
		Engine:           "sarvam",
	}, nil
}

func learnerNameOrFriend(userName string) string {
	learner := strings.TrimSpace(userName)
	if learner == "" {
		return "friend"
	}
	return learner
}

func soloNudgeResponse(userName string, step int, coachLang coachLanguageSpec) TurnResponse {
	learner := learnerNameOrFriend(userName)
	msg := fmt.Sprintf("%s, you already have the line. This time say it yourself. I'm listening.", learner)
	if coachLang.Code == "hi-IN" {
		msg = fmt.Sprintf("%s, line tumhare paas hai. Is baar khud bolo. Main sun raha hoon.", learner)
	}
	return TurnResponse{
		Mode:           "hint",
		HintText:       msg,
		MustRepeatSolo: true,
		NextHelpLevel:  2,
		NextStep:       step,
		SpeakerName:    "Coach",
		SpeakerGender:  "female",
		SpeakerRole:    "tutor",
		Engine:         "local",
	}
}

func localUpgradeResponse(userName, spoken string, step int, coachLang coachLanguageSpec) TurnResponse {
	learner := learnerNameOrFriend(userName)
	line := tightenRamble(spoken, 12)
	aside := fmt.Sprintf("The meaning landed, %s. Drop the extra words and say this once: \"%s\".", learner, line)
	if coachLang.Code == "hi-IN" {
		aside = fmt.Sprintf("%s, baat samajh aa gayi. Extra shabd hatao aur sirf yeh ek baar bolo: \"%s\".", learner, line)
	}
	return TurnResponse{
		Mode:             "upgrade",
		TutorHindi:       aside,
		SuggestedEnglish: line,
		WordByWord:       []WordHint{{Phrase: line, Meaning: "one clean line"}},
		RehearsalActive:  true,
		RehearsalTarget:  line,
		NextHelpLevel:    0,
		NextStep:         step,
		ComposureScore:   58,
		StanceSignal:     "needs_rescue",
		SpeakerName:      "Coach",
		SpeakerGender:    "female",
		SpeakerRole:      "tutor",
		Engine:           "local",
	}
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

func runSarvamNPCTurn(key string, reqData TurnRequest, brief, twist, userPrompt string, msgs []map[string]string, nativeLang, targetLang coachLanguageSpec) (*TurnResponse, error) {
	personaName, personaGender, personaRole := pickTurnPersona(reqData.SceneID, reqData.TurnCount)
	replyLangName := targetLang.Name
	if reqData.SceneID == "learn_skill" || reqData.SceneID == "lang_path" {
		replyLangName = nativeLang.Name
	}

	// Explicit session finish OR deep natural conclusion (>= 6 user turns)
	if reqData.FinishSession {
		sys := fmt.Sprintf(`%s
The learner chose to finish the session cleanly and review their Report Card.
BE HONEST (no fake praise!): Score strictly against real fluency — broken/Hinglish turns earn clarityScore 4-6 and confidenceScore 4-6; only clear fluent %s replies earn 8-10.
Write a crisp 1-2 sentence closing line in %s, AND generate a surgical Report Card grounded strictly in the conversation history above:
- "beforeLine": quote the learner's ACTUAL weakest or Hinglish turn verbatim from history.
- "afterLine": write a sharper, natural %s upgrade of THAT EXACT beforeLine.
- "difficultSentences": list 1-2 clean polished phrases strictly in valid %s (NEVER put broken Hinglish inside the "english" field!) with their natural %s meaning.
Return ONLY valid JSON:
{
  "npcReply": "...",
  "shouldComplete": true,
  "reportCard": {
    "clarityScore": 6,
    "confidenceScore": 7,
    "strength": "what actually worked well without exaggerating",
    "improvementTip": "one specific actionable upgrade",
    "beforeLine": "exact weak learner quote from history",
    "afterLine": "polished upgrade of THAT exact line",
    "consistencyVerdict": "1-sentence assessment of composure, flow, and pushback resistance",
    "difficultSentences": [{"english": "polished target-language phrase (NEVER Hinglish)", "hindi": "natural meaning in %s"}],
    "realLifeTask": "one concrete 1-minute real-world challenge today"
  }
}`, brief, replyLangName, replyLangName, targetLang.Name, targetLang.Name, nativeLang.Name, nativeLang.Name)
		fullMsgs := append([]map[string]string{{"role": "system", "content": sys}}, msgs...)
		if strings.TrimSpace(reqData.UserText) != "" {
			fullMsgs = append(fullMsgs, map[string]string{"role": "user", "content": userPrompt})
		} else {
			fullMsgs = append(fullMsgs, map[string]string{"role": "user", "content": "Please wrap up our conversation and give me my Report Card."})
		}

		rawContent, err := callSarvamChat(key, fullMsgs, 1100)
		if err != nil {
			return nil, err
		}
		var parsed struct {
			NpcReply   string      `json:"npcReply"`
			ReportCard *ReportCard `json:"reportCard"`
		}
		_ = json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed)
		if strings.TrimSpace(parsed.NpcReply) == "" {
			parsed.NpcReply = "Great session today! Here is your personal Report Card."
		}
		if parsed.ReportCard == nil {
			fb := localFallbackTurn(reqData)
			parsed.ReportCard = fb.ReportCard
		}
		return &TurnResponse{
			Mode:          "npc",
			NpcReply:      parsed.NpcReply,
			NextHelpLevel: 0,
			NextStep:      reqData.Step + 1,
			Completed:     true,
			ReportCard:    parsed.ReportCard,
			SpeakerName:   personaName,
			SpeakerGender: personaGender,
			SpeakerRole:   personaRole,
			Engine:        "sarvam",
		}, nil
	}

	// Ongoing open-ended multi-turn exchange (5-10 min capable; surprise introduced smoothly around turn 1-2)
	phaseHint := "Keep this live multi-turn conversation flowing naturally! React directly to what the learner just said/asked in 1-2 short spoken sentences and keep the dialogue engaging."
	isSurprise := false
	if reqData.SceneID == "debate" {
		phaseHint = fmt.Sprintf("You are %s (%s). Directly rebut or build on the learner's latest point in 1-2 sharp sentences and throw a probing follow-up question so the debate stays alive!", personaName, personaRole)
		isSurprise = reqData.Step == 1
	} else if reqData.SceneID == "public_speaking" {
		phaseHint = fmt.Sprintf("You are %s (%s). React briefly to what the speaker just explained and ask ONE pointed, realistic audience question grounded in their pitch and the live context!", personaName, personaRole)
		isSurprise = reqData.Step == 1
	} else if reqData.SceneID == "learn_skill" {
		stageGoal := "STEP 1 (Core Idea): Teach what the concept actually is and why it exists in simple terms using ONE everyday Indian analogy, then ask them to explain that core idea back in 1 line."
		if reqData.Step == 1 {
			stageGoal = "STEP 2 (How It Works Under the Hood): Briefly confirm or gently fix their Step 1 answer in 1 short sentence (NEVER repeat Step 1's definition!), then teach the concrete step-by-step mechanism/workflow behind it, and end with a quick 'what happens next?' question."
		} else if reqData.Step >= 2 {
			stageGoal = "STEP 3 (Real-World Edge Case): Briefly react to their answer, then introduce one realistic tricky case, failure, or limitation (never repeating earlier analogies verbatim), and challenge them with a 'what would you do / what happens if...' '?' twist."
		}
		vagueNote := ""
		if isVagueLearnAnswer(userPrompt) {
			vagueNote = " Since they just said they're ready or gave a tiny reply, DO NOT lecture or skip explanation—immediately teach this step clearly in plain language and ask 1 concrete check question."
		}
		phaseHint = fmt.Sprintf("You are %s teaching %q in %s. %s Keep it to 2-3 punchy spoken sentences (<= 65 words). Never end without a concrete '?' check question.%s", personaName, reqData.CustomTopic, nativeLang.Name, stageGoal, vagueNote)
	} else if reqData.SceneID == "lang_path" {
		fade := "They are early in this beat: you may give ONE short target phrase in quotes."
		if reqData.CleanStreak == 1 {
			fade = "SCAFFOLD FADE: they just succeeded. Give only 2-3 starter keywords in the target language, not the full sentence."
		} else if reqData.CleanStreak >= 2 {
			fade = "SCAFFOLD FADE: they succeeded twice. Describe the situation only. Do not give the sentence. End with '?' so they speak solo."
		}
		phaseHint = fmt.Sprintf("You are Coach Meera. %s If their line was broken or rambling, set coachBreak true instead of moving on.", fade)
	} else if reqData.Step == 1 {
		phaseHint = fmt.Sprintf("React directly to what the learner just said in 1 sentence, and naturally weave in a realistic situation twist/wrinkle inspired by: %q. Leave room for their reply!", twist)
		isSurprise = true
	}

	allowNaturalFinish := reqData.Step >= 6
	finishInstruction := `Keep "shouldComplete": false so the conversation keeps flowing naturally (do NOT end early unless the session has already run 6+ turns and truly concluded).`
	if allowNaturalFinish {
		finishInstruction = `The session has run several turns. Set "shouldComplete": true ONLY if the conversation genuinely feels finished, otherwise set "shouldComplete": false to keep talking.`
	}

	jsonShape := `{"npcReply":"...","shouldComplete":false,"coachBreak":false,"upgradeLine":"","coachAside":""}`
	coachRule := fmt.Sprintf(` STRICT GRAMMAR & COACHING GATE (CHECK BEFORE ROLEPLAYING):
You are a sharp language coach inside this scene. NEVER let broken grammar slide just because you understood the meaning!
Check the learner's latest line for grammar slips, wrong tense ("yesterday I am go"), missing helper/preposition ("I doing UPI", "I want ask"), or fillers/rambling:
- Short natural answers ("Yes please", "Iced tea", "By UPI", "Sure") -> fluent! Set coachBreak:false and reply as the character.
- Unnatural/broken grammar or ramble -> MUST set coachBreak:true, leave npcReply:"", write 2 short sentences in %s in coachAside (acknowledge what they meant, name the one grammar fix, and ask them to repeat upgradeLine), and put ONE crisp, grammatically natural phrase (<= 12 words) in %s in upgradeLine. Never give fake praise when grammar was broken.`, nativeLang.Name, targetLang.Name)
	if reqData.SceneID == "learn_skill" {
		jsonShape = `{"npcReply":"...","shouldComplete":false}`
		coachRule = ` TEACHING QUALITY GATE: Do NOT judge English grammar in Learn a Skill! Focus strictly on whether the learner understood the concept. Always populate "npcReply" cleanly in conversational mother tongue, progressing forward step by step without repeating earlier lines.`
	}

	recallNote := ""
	if priorUser := recallWeakness(reqData.History, nativeLang, targetLang, reqData.SceneID); priorUser != "" && reqData.TurnCount >= 3 && reqData.TurnCount%3 == 0 {
		recallNote = fmt.Sprintf(" PERSONAL RECALL (required this turn): earlier they stumbled on %q. Before any new idea, ask them to handle that exact slip once, in one short question.", priorUser)
	}

	sentenceRule := "Keep npcReply to at most 2 short sentences."
	if reqData.SceneID == "learn_skill" {
		sentenceRule = "Keep npcReply to 2-3 clear spoken sentences (max 65 words)."
	}

	sys := fmt.Sprintf(`%s
Variation seed: %d | Turn %d. The learner just said: %q.%s
%s
%s%s
Speak strictly in %s (never switch away unless the persona rule specifies %s). %s
Return ONLY valid JSON: %s`, brief, reqData.SessionSeed, reqData.TurnCount, userPrompt, recallNote, phaseHint, finishInstruction, coachRule, replyLangName, nativeLang.Name, sentenceRule, jsonShape)

	fullMsgs := append([]map[string]string{{"role": "system", "content": sys}}, msgs...)
	fullMsgs = append(fullMsgs, map[string]string{"role": "user", "content": userPrompt})

	rawContent, err := callSarvamChat(key, fullMsgs, 420)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		NpcReply       string        `json:"npcReply"`
		ShouldComplete bool          `json:"shouldComplete"`
		CoachBreak     bool          `json:"coachBreak"`
		UpgradeLine    string        `json:"upgradeLine"`
		CoachAside     string        `json:"coachAside"`
		Quiz           *QuizQuestion `json:"quiz"`
		VisualFlow     *VisualFlow   `json:"visualFlow"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(rawContent)), &parsed); err != nil {
		cleanPlain := strings.TrimSpace(rawContent)
		if cleanPlain == "" || strings.HasPrefix(cleanPlain, "{") {
			return nil, fmt.Errorf("empty npc reply")
		}
		parsed.NpcReply = cleanPlain
	}
	if parsed.CoachBreak {
		if strings.TrimSpace(parsed.UpgradeLine) != "" {
			aside := clampSpoken(firstNonEmpty(parsed.CoachAside, parsed.NpcReply), 2, 40)
			line := clampSpoken(parsed.UpgradeLine, 1, 14)
			return &TurnResponse{
				Mode:             "upgrade",
				TutorHindi:       aside,
				SuggestedEnglish: line,
				WordByWord:       []WordHint{{Phrase: line, Meaning: "say this once"}},
				RehearsalActive:  true,
				RehearsalTarget:  line,
				NextHelpLevel:    0,
				NextStep:         reqData.Step,
				ComposureScore:   58,
				StanceSignal:     "needs_rescue",
				SpeakerName:      "Coach",
				SpeakerGender:    "female",
				SpeakerRole:      "tutor",
				Engine:           "sarvam",
			}, nil
		}
		if strings.TrimSpace(parsed.NpcReply) == "" && strings.TrimSpace(parsed.CoachAside) != "" {
			parsed.NpcReply = strings.TrimSpace(parsed.CoachAside)
		}
	}
	if strings.TrimSpace(parsed.NpcReply) == "" {
		return nil, fmt.Errorf("empty npc reply")
	}
	if reqData.SceneID == "learn_skill" {
		parsed.NpcReply = clampSpoken(parsed.NpcReply, 3, 68)
	} else {
		parsed.NpcReply = clampSpoken(parsed.NpcReply, 2, 42)
	}

	if allowNaturalFinish && parsed.ShouldComplete {
		// Upgrade cleanly into final report card
		finReq := reqData
		finReq.FinishSession = true
		if finRes, finErr := runSarvamNPCTurn(key, finReq, brief, twist, userPrompt, msgs, nativeLang, targetLang); finErr == nil {
			finRes.NpcReply = parsed.NpcReply
			return finRes, nil
		}
	}

	var validQuiz *QuizQuestion
	if parsed.Quiz != nil && strings.TrimSpace(parsed.Quiz.Prompt) != "" && len(parsed.Quiz.Options) >= 2 {
		validQuiz = parsed.Quiz
	}
	var validFlow *VisualFlow
	if parsed.VisualFlow != nil && len(parsed.VisualFlow.Nodes) >= 2 {
		validFlow = parsed.VisualFlow
	} else if reqData.SceneID == "learn_skill" && reqData.Step%3 == 0 {
		validFlow = fallbackVisualFlow(firstNonEmpty(reqData.CustomTopic, "this idea"))
	}

	return &TurnResponse{
		Mode:           "npc",
		NpcReply:       parsed.NpcReply,
		Quiz:           validQuiz,
		VisualFlow:     validFlow,
		IsSurprise:     isSurprise,
		NextHelpLevel:  0,
		MustRepeatSolo: false,
		NextStep:       reqData.Step + 1,
		Completed:      false,
		SpeakerName:    personaName,
		SpeakerGender:  personaGender,
		SpeakerRole:    personaRole,
		Engine:         "sarvam",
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
	nativeCode := strings.TrimSpace(reqData.NativeLang)
	if nativeCode == "" {
		nativeCode = reqData.CoachLang
	}
	nativeLang := resolveLanguage(nativeCode, "hi-IN")
	targetLang := resolveLanguage(reqData.TargetLang, "en-IN")

	brief := sceneBrief(reqData.SceneID, reqData.UserName, reqData.UserCity, goal, twist, targetLang.Name, nativeLang.Name, reqData.CustomTopic, reqData.LiveContext)
	if docCtx := strings.TrimSpace(reqData.DocumentContext); docCtx != "" {
		if len(docCtx) > 1600 {
			docCtx = docCtx[:1600]
		}
		brief += fmt.Sprintf(" The learner uploaded their own resume/notes excerpt: %q. Ground your follow-up question or Feynman misconception directly in this material.", docCtx)
	}
	ctxLabel := sceneContextLabel(reqData.SceneID)

	lastNpc := ""
	for i := len(reqData.History) - 1; i >= 0; i-- {
		if reqData.History[i].Role == "npc" {
			lastNpc = reqData.History[i].Text
			break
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
		userPrompt = "[Learner clicked Finish or Help]"
	}

	// Explicit manual Finish & Grade click -> skip stuck/Prism gating and produce holistic Report Card
	if reqData.FinishSession {
		return runSarvamNPCTurn(key, reqData, brief, twist, userPrompt, msgs, nativeLang, targetLang)
	}

	// Coach word-by-word practice loop before going back to NPC
	if rehearsalPhrase := strings.TrimSpace(reqData.RehearsalTarget); rehearsalPhrase != "" {
		return runSarvamCoachRehearsal(key, reqData.UserName, rehearsalPhrase, reqData.UserText, reqData.Step, reqData.RehearsalAttempts, nativeLang, targetLang)
	}

	// A long, filler-stuffed, or clearly ungrammatical turn triggers one concise Coach correction immediately.
	if isRambling(reqData.UserText) || needsGrammarUpgrade(reqData.UserText, targetLang, reqData.SceneID) {
		return runSurgicalUpgrade(key, reqData.UserName, lastNpc, userPrompt, reqData.Step, nativeLang, targetLang)
	}

	// Freeze ladder: full line, then keywords only, then solo. One model call, no Prism wait.
	if isStuckForLanguage(reqData.UserText, reqData.HesitationMs, nativeLang, targetLang, reqData.SceneID) {
		direct := wantsDirectCoachForLanguage(reqData.UserText, targetLang)
		if !direct && reqData.HelpLevel >= 2 {
			fb := soloNudgeResponse(reqData.UserName, reqData.Step, nativeLang)
			return &fb, nil
		}
		if !direct && reqData.HelpLevel == 1 {
			res, err := runSarvamHint(key, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, nativeLang, targetLang)
			if res != nil {
				res.NextHelpLevel = 2
				res.ComposureScore = 42
				res.StanceSignal = "needs_rescue"
			}
			return res, err
		}
		res, err := runSarvamTutor(key, reqData.UserName, ctxLabel, goal, lastNpc, userPrompt, reqData.Step, nativeLang, targetLang)
		if res != nil {
			res.NextHelpLevel = 1
			res.ComposureScore = 42
			res.StanceSignal = "needs_rescue"
		}
		return res, err
	}

	res, err := runSarvamNPCTurn(key, reqData, brief, twist, userPrompt, msgs, nativeLang, targetLang)
	if res != nil && res.ComposureScore == 0 && res.Mode == "npc" {
		res.ComposureScore = 82
		res.StanceSignal = "composed"
	}
	return res, err
}

func runSurgicalUpgrade(key, userName, lastNpc, spoken string, step int, coachLang, targetLang coachLanguageSpec) (*TurnResponse, error) {
	learner := learnerNameOrFriend(userName)
	local := localUpgradeResponse(userName, spoken, step, coachLang)
	sys := fmt.Sprintf(`You are a sharp, human %s-speaking tutor helping %s practice fluent %s.
The other person asked: %q.
The learner spoke a broken, ungrammatical, or filler-heavy line: %q.
Fix ONLY ONE high-impact grammar or phrasing mistake cleanly:
- "coachAside": Write strictly in %s (Devanagari for Hindi words, Latin for quoted %s phrases), max 2 short sentences. Sentence 1: acknowledge their meaning briefly and name the ONE exact fix (e.g. say "I'm paying by UPI" instead of "I doing UPI"). Sentence 2: invite %s to say upgradeLine out loud once cleanly. Never list grammar jargon and never say "great job" for broken grammar.
- "upgradeLine": ONE natural, 100%% grammatically accurate %s sentence (<= 12 words) answering %q directly.
Return ONLY valid JSON: {"coachAside":"...","upgradeLine":"..."}`, coachLang.Name, learner, targetLang.Name, lastNpc, spoken, coachLang.Name, targetLang.Name, learner, targetLang.Name, lastNpc)
	raw, err := callSarvamChat(key, []map[string]string{
		{"role": "system", "content": sys},
		{"role": "user", "content": spoken},
	}, 380)
	if err != nil {
		return &local, nil
	}
	var parsed struct {
		CoachAside  string `json:"coachAside"`
		UpgradeLine string `json:"upgradeLine"`
	}
	if json.Unmarshal([]byte(extractJSONObject(raw)), &parsed) != nil || strings.TrimSpace(parsed.UpgradeLine) == "" {
		return &local, nil
	}
	line := clampSpoken(parsed.UpgradeLine, 1, 14)
	aside := clampSpoken(firstNonEmpty(parsed.CoachAside, local.TutorHindi), 2, 40)
	return &TurnResponse{
		Mode:             "upgrade",
		TutorHindi:       aside,
		SuggestedEnglish: line,
		WordByWord:       []WordHint{{Phrase: line, Meaning: "say this once"}},
		RehearsalActive:  true,
		RehearsalTarget:  line,
		NextHelpLevel:    0,
		NextStep:         step,
		ComposureScore:   58,
		StanceSignal:     "needs_rescue",
		SpeakerName:      "Coach",
		SpeakerGender:    "female",
		SpeakerRole:      "tutor",
		Engine:           "sarvam",
	}, nil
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
	nativeCode := strings.TrimSpace(reqData.NativeLang)
	if nativeCode == "" {
		nativeCode = reqData.CoachLang
	}
	nativeSpec := resolveLanguage(nativeCode, "hi-IN")
	targetSpec := resolveLanguage(reqData.TargetLang, "en-IN")
	personaName, personaGender, personaRole := pickTurnPersona(reqData.SceneID, reqData.TurnCount)

	if !reqData.FinishSession {
		if rehearsalPhrase := strings.TrimSpace(reqData.RehearsalTarget); rehearsalPhrase != "" {
			return localCoachRehearsal(reqData.UserName, rehearsalPhrase, text, reqData.Step, reqData.RehearsalAttempts, nativeSpec, targetSpec)
		}
	}

	if !reqData.FinishSession && (isRambling(text) || needsGrammarUpgrade(text, targetSpec, reqData.SceneID)) {
		return localUpgradeResponse(reqData.UserName, text, reqData.Step, nativeSpec)
	}

	if !reqData.FinishSession && isStuckForLanguage(text, reqData.HesitationMs, nativeSpec, targetSpec, reqData.SceneID) {
		if !wantsDirectCoachForLanguage(text, targetSpec) && reqData.HelpLevel >= 2 {
			return soloNudgeResponse(reqData.UserName, reqData.Step, nativeSpec)
		}
		if reqData.HelpLevel == 1 && !wantsDirectCoachForLanguage(text, targetSpec) {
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
				NextHelpLevel: 2,
				NextStep:      reqData.Step,
				Engine:        "local",
			}
		}

		resp := localSceneTutorTemplate(reqData.SceneID, reqData.Step)
		if intro, ok := localCoachIntros[nativeSpec.Code]; ok {
			resp.TutorHindi = intro
		}
		resp.MustRepeatSolo = false
		resp.RehearsalActive = true
		resp.RehearsalTarget = resp.SuggestedEnglish
		resp.NextHelpLevel = 1
		resp.SpeakerName = "Coach"
		resp.SpeakerGender = "female"
		resp.SpeakerRole = "tutor"
		return resp
	}

	if reqData.FinishSession || reqData.Step >= 6 {
		reports := map[string]struct {
			closing string
			card    ReportCard
		}{
			"cafe": {
				closing: "Awesome, coming right up! Your order will be ready in two minutes — enjoy!",
				card: ReportCard{
					ClarityScore:       8,
					ConfidenceScore:    9,
					Strength:           "You handled a sudden menu/payment change politely without panicking.",
					ImprovementTip:     "Use softening phrases like 'Could I have...' or 'Instead, I'll take...' for even smoother tone.",
					ConsistencyVerdict: "Consistent polite framing across multi-turn counter follow-ups.",
					DifficultSentences: []SavedSentence{
						{English: "Could I please get a cold coffee with less sugar?", Hindi: "Kya mujhe kam cheeni ke saath cold coffee mil sakti hai?"},
						{English: "That is totally fine, I will take an iced tea instead.", Hindi: "Koi baat nahi, main iske badle iced tea lunga."},
					},
					RealLifeTask: "Visit your nearest café or tea stall today and order your drink in " + targetSpec.Name + ".",
				},
			},
			"office": {
				closing: "Great answer — you explained the 'why' clearly and stayed calm under pressure. We'll be in touch soon!",
				card: ReportCard{
					ClarityScore:       9,
					ConfidenceScore:    8,
					Strength:           "You answered an unexpected follow-up directly instead of repeating memorized lines.",
					ImprovementTip:     "Keep answers structured: 1 sentence context, 1 sentence what you built, 1 sentence impact.",
					ConsistencyVerdict: "Held your technical reasoning steadily through follow-up questioning.",
					DifficultSentences: []SavedSentence{
						{English: "I built a voice coach app to help learners speak fluently.", Hindi: "Maine learners ko fluently bolne me madad karne ke liye voice coach app banaya."},
						{English: "My main focus was keeping responses fast and natural.", Hindi: "Mera main focus jawab ko tez aur natural rakhna tha."},
					},
					RealLifeTask: "Explain your current project out loud to a friend or mirror in 30 seconds in " + targetSpec.Name + " today.",
				},
			},
			"park": {
				closing: "You've got it! Follow that path and you'll reach in five minutes. Have a great day!",
				card: ReportCard{
					ClarityScore:       8,
					ConfidenceScore:    9,
					Strength:           "You approached a stranger politely and adapted when the route changed.",
					ImprovementTip:     "Repeat the key landmark back ('So, turn right after the gate?') to double-check directions.",
					ConsistencyVerdict: "Clear conversational pacing and polite confirmation.",
					DifficultSentences: []SavedSentence{
						{English: "Excuse me, could you tell me the way to the metro station?", Hindi: "Maaf kijiyega, kya aap metro station ka rasta bata sakte hain?"},
						{English: "Which alternate gate should I take?", Hindi: "Mujhe kaunsa doosra gate lena chahiye?"},
					},
					RealLifeTask: "Next time you are outside, ask someone a quick direction or time question politely in " + targetSpec.Name + ".",
				},
			},
			"public_speaking": {
				closing: "Big round of applause! You owned the stage and handled that audience Q&A cleanly.",
				card: ReportCard{
					ClarityScore:       9,
					ConfidenceScore:    9,
					Strength:           "You opened clearly and stayed composed when challenged by audience questions.",
					ImprovementTip:     "Pause for 1 second before answering a tough question — it makes you sound authoritative.",
					ConsistencyVerdict: "Maintained strong stage presence and calm delivery.",
					DifficultSentences: []SavedSentence{
						{English: "Great question! Here is how we handle that in real life.", Hindi: "Bahut achha sawaal! Asal zindagi me hum ise aise handle karte hain."},
						{English: "Let me give you one concrete real-world example.", Hindi: "Main aapko ek real-world example deta hoon."},
					},
					RealLifeTask: "Record a 45-second voice note pitching your topic out loud in " + targetSpec.Name + ".",
				},
			},
			"debate": {
				closing: "Sharp rebuttal! Both debaters felt the heat—you held your ground with calm logic.",
				card: ReportCard{
					ClarityScore:       8,
					ConfidenceScore:    9,
					Strength:           "You respected the opposing view while defending your core argument.",
					ImprovementTip:     "Use bridge phrases like 'That's a fair concern, however...' before dropping your strongest point.",
					ConsistencyVerdict: "Stood firm under multi-speaker pushback without conceding your premise.",
					DifficultSentences: []SavedSentence{
						{English: "That is a fair point, however real-world evidence shows otherwise.", Hindi: "Yeh point sahi hai, lekin real-world evidence kuch aur dikhata hai."},
						{English: "Let us separate short-term convenience from long-term impact.", Hindi: "Chaliye short-term aasani aur long-term asar ko alag dekhte hain."},
					},
					RealLifeTask: "Pick one headline tonight and speak two points for and against it out loud in " + targetSpec.Name + ".",
				},
			},
			"learn_skill": {
				closing: "Maza aa gaya! You understood the concept and caught the trick—great Desi explanation session!",
				card: ReportCard{
					ClarityScore:       9,
					ConfidenceScore:    9,
					Strength:           "You stayed curious, connected abstract ideas to everyday desi examples, and reasoned step by step.",
					ImprovementTip:     "Try explaining this concept back to a friend in 3 simple sentences tonight without using jargon.",
					ConsistencyVerdict: "Active curiosity and strong conceptual recall.",
					DifficultSentences: []SavedSentence{
						{English: "Think of it like a chai tapri queue—first in, first served!", Hindi: "Ise chai tapri ki line samjho—jo pehle aaya, uska number pehle!"},
					},
					RealLifeTask: "Teach this exact concept to one friend or younger sibling using a funny food analogy today.",
				},
			},
			"lang_path": {
				closing: "Awesome progress! You practiced real-world phrases in live conversation instead of memorizing textbook rules.",
				card: ReportCard{
					ClarityScore:       8,
					ConfidenceScore:    9,
					Strength:           "You stepped into a real-life situation and spoke practical survival lines cleanly.",
					ImprovementTip:     "Replay today's target phrase once more tonight and try using it with a friend tomorrow.",
					ConsistencyVerdict: "Steady progression across guided real-world steps.",
					DifficultSentences: []SavedSentence{
						{English: "Excuse me, how much is a ticket to the main market?", Hindi: "Maaf kijiyega, main market ka ticket kitne ka hai?"},
					},
					RealLifeTask: "Speak one polite greeting + request out loud in " + targetSpec.Name + " at a shop or metro today.",
				},
			},
			"networking": {
				closing: "Loved chatting with you! Let's stay connected — enjoy the rest of the meetup.",
				card: ReportCard{
					ClarityScore:       9,
					ConfidenceScore:    9,
					Strength:           "You kept the conversation two-way instead of giving one-word answers.",
					ImprovementTip:     "Always end your intro with an open question ('What are you building lately?') to keep flow natural.",
					ConsistencyVerdict: "Natural curiosity and warm rapport across turns.",
					DifficultSentences: []SavedSentence{
						{English: "Nice to meet you! What kind of projects are you working on lately?", Hindi: "Milkar achha laga! Aajkal aap kis tarah ke projects par kaam kar rahe hain?"},
					},
					RealLifeTask: "Say hello and strike up a 2-sentence chat with someone new at college or work today.",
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
			NextStep:      reqData.Step + 1,
			Completed:     true,
			ReportCard:    &entry.card,
			SpeakerName:   personaName,
			SpeakerGender: personaGender,
			SpeakerRole:   personaRole,
			Engine:        "local",
		}
	}

	if reqData.SceneID == "lang_path" {
		steps := []string{
			fmt.Sprintf("Great start! Let's try an everyday %s survival line: imagine you're at a tea stall in %s. Say \"Excuse me, one cup of tea please\" in %s!", targetSpec.Name, firstNonEmpty(reqData.UserCity, "your city"), targetSpec.Name),
			fmt.Sprintf("Nice! Now the shopkeeper smiles and asks \"Hot or iced, and sugar?\". Reply naturally in %s!", targetSpec.Name),
			fmt.Sprintf("Awesome! Final real-world twist: he says only UPI works right now. Ask \"Could I scan your QR code?\" in %s!", targetSpec.Name),
		}
		return TurnResponse{
			Mode:          "npc",
			NpcReply:      steps[reqData.Step%len(steps)],
			NextHelpLevel: 0,
			NextStep:      reqData.Step + 1,
			SpeakerName:   "Meera · Language Coach",
			SpeakerGender: "female",
			SpeakerRole:   "moderator",
			Engine:        "local",
		}
	}

	if reqData.SceneID == "learn_skill" {
		topic := strings.TrimSpace(reqData.CustomTopic)
		if topic == "" {
			topic = "this concept"
		}
		analogies := []string{
			fmt.Sprintf("Arre yaar, %s bilkul garam Aloo ke Parathe aur dahi jaisa hai! Ek layer upar, ek layer andar—ab batao agar main butter bhool jaaun toh kya hoga?", topic),
			fmt.Sprintf("Mast! Ab socho Chole Bhature ki plate hai—%s me bhi main hero ek hi cheez hoti hai, baaki sab chutney hai. Tumhare hisaab se iska asli real-life use kahan hota hai?", topic),
			fmt.Sprintf("Ek second, gully cricket wala twist! Agar %s me ek rule ulta kar dein, toh match jeetega kaun? Zara apni bhasha me samjhao mujhe!", topic),
		}
		return TurnResponse{
			Mode:          "npc",
			NpcReply:      analogies[reqData.Step%len(analogies)],
			Quiz:          fallbackLearnSkillQuiz(topic, nativeSpec),
			NextHelpLevel: 0,
			NextStep:      reqData.Step + 1,
			SpeakerName:   personaName,
			SpeakerGender: personaGender,
			SpeakerRole:   personaRole,
			Engine:        "local",
		}
	}

	if reqData.Step == 0 {
		surprises := map[string][]string{
			"cafe": {
				"Oh! Sorry, our cold coffee blender just stopped working. Would you like an iced Americano or hot masala chai instead?",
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
				"Great opening! Quick audience question: what proves this actually works when someone tries it on day one?",
				"Strong hook! What happens in the real world when your biggest assumption fails?",
			},
			"debate": {
				"Good point, let me push back right there: isn't that taking the easy shortcut instead of fixing the root problem?",
				"Interesting claim—yet real-world data often contradicts that. How do you defend your side against practical tradeoffs?",
			},
			"networking": {
				"Oh awesome! What is one project or skill you are genuinely obsessed with learning right now?",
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
			Mode:          "npc",
			NpcReply:      twistReply,
			IsSurprise:    true,
			NextHelpLevel: 0,
			NextStep:      1,
			SpeakerName:   personaName,
			SpeakerGender: personaGender,
			SpeakerRole:   personaRole,
			Engine:        "local",
		}
	}

	// Step >= 1 ongoing open-ended conversational follow-up
	followUps := map[string][]string{
		"cafe":            {"Got it! Would you like it regular or large, and are you having it here or takeaway?", "Cool choice—anything else to go with that, maybe a sandwich or brownie?"},
		"office":          {"Fair point! And how did you measure whether users actually liked or trusted that feature?", "Makes sense. Tell me about a tricky bug or disagreement you solved while building it."},
		"park":            {"Awesome! Once you pass the fountain, take the shaded path on the left—do you want the landmark near the exit too?", "Perfect, you can't miss it from there. Are you meeting someone nearby or exploring the city?"},
		"public_speaking": {"That clears up the first part! Another hand in the back row—how does this scale over the next two years?", "Sharp answer! One last follow-up from the front row: what should every listener do differently starting tomorrow?"},
		"debate":          {"Wait a second—you addressed half the critique, not the cost side! Who actually pays the price if your side wins?", "I hear that counter, yet what about the edge cases you left out? Give me one concrete example."},
		"networking":      {"Love that energy! Wait, what drew you to that problem in the first place?", "Totally agree! Are you looking to collaborate on something similar soon?"},
	}
	fPool := followUps[reqData.SceneID]
	if len(fPool) == 0 {
		fPool = followUps["cafe"]
	}
	return TurnResponse{
		Mode:          "npc",
		NpcReply:      fPool[reqData.Step%len(fPool)],
		NextHelpLevel: 0,
		NextStep:      reqData.Step + 1,
		SpeakerName:   personaName,
		SpeakerGender: personaGender,
		SpeakerRole:   personaRole,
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

	nativeCode := strings.TrimSpace(reqData.NativeLang)
	if nativeCode == "" {
		nativeCode = reqData.CoachLang
	}
	if reqData.IncludeAudio && key != "" {
		costPaise += attachTurnSpeech(key, reqData.SceneID, reqData.TargetLang, nativeCode, reqData.ClonedVoiceID, reqData.UseVoiceClone, &out)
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

func pickPersonaVoice(role, sceneID, speakerGender, targetLang, nativeLang string) voiceProfile {
	if role == "tutor" {
		spec := resolveLanguage(nativeLang, "hi-IN")
		return voiceProfile{Speaker: spec.Speaker, Lang: spec.TTSCode, Pace: 1.01, Pitch: 0.03}
	}
	if sceneID == "learn_skill" {
		spec := resolveLanguage(nativeLang, "hi-IN")
		speaker := spec.FemaleSpeaker
		if speakerGender == "male" && spec.MaleSpeaker != "" {
			speaker = spec.MaleSpeaker
		}
		if speaker == "" {
			speaker = spec.Speaker
		}
		return voiceProfile{Speaker: speaker, Lang: spec.TTSCode, Pace: 1.03, Pitch: 0.06}
	}
	targetSpec := resolveLanguage(targetLang, "en-IN")
	if targetSpec.Code != "en-IN" {
		speaker := targetSpec.FemaleSpeaker
		if speakerGender == "male" && targetSpec.MaleSpeaker != "" {
			speaker = targetSpec.MaleSpeaker
		}
		if speaker == "" {
			speaker = targetSpec.Speaker
		}
		return voiceProfile{Speaker: speaker, Lang: targetSpec.TTSCode, Pace: 1.02, Pitch: 0.02}
	}
	switch sceneID {
	case "office":
		if speakerGender == "female" {
			return voiceProfile{Speaker: "aparna_en_edtech", Lang: "en-IN", Pace: 1.02, Pitch: 0.0}
		}
		return voiceProfile{Speaker: "dev_en_conversational", Lang: "en-IN", Pace: 1.03, Pitch: 0.0}
	case "park":
		if speakerGender == "female" {
			return voiceProfile{Speaker: "ishita_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
		}
		return voiceProfile{Speaker: "sunny_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
	case "debate":
		if speakerGender == "female" {
			if role == "moderator" {
				return voiceProfile{Speaker: "ishita_en_social", Lang: "en-IN", Pace: 1.03, Pitch: 0.02}
			}
			return voiceProfile{Speaker: "aparna_en_edtech", Lang: "en-IN", Pace: 1.03, Pitch: -0.04}
		}
		return voiceProfile{Speaker: "shubh_en_ads", Lang: "en-IN", Pace: 1.03, Pitch: -0.10}
	case "networking":
		return voiceProfile{Speaker: "ritu_en_reels", Lang: "en-IN", Pace: 1.07, Pitch: 0.14}
	case "public_speaking":
		if speakerGender == "male" {
			return voiceProfile{Speaker: "sunny_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
		}
		return voiceProfile{Speaker: "ishita_en_social", Lang: "en-IN", Pace: 1.04, Pitch: 0.05}
	default:
		if speakerGender == "male" {
			return voiceProfile{Speaker: "dev_en_conversational", Lang: "en-IN", Pace: 1.03, Pitch: 0.02}
		}
		return voiceProfile{Speaker: "simran_en_sales", Lang: "en-IN", Pace: 1.04, Pitch: 0.04}
	}
}

func pickVoiceProfile(role, sceneID, coachLang string) voiceProfile {
	return pickPersonaVoice(role, sceneID, "", "en-IN", coachLang)
}

func pickTTSSpeaker(role, sceneID, coachLang string) (speaker string, lang string, pace float64) {
	vp := pickVoiceProfile(role, sceneID, coachLang)
	return vp.Speaker, vp.Lang, vp.Pace
}

func synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, speakerGender, targetLang, nativeLang string) ([]byte, string, string, bool, error) {
	vp := pickPersonaVoice(role, sceneID, speakerGender, targetLang, nativeLang)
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

func synthesizeSarvamSpeechStream(key, text, role, languageCode, speakerGender, sceneID, targetLang, nativeLang string) ([]byte, string, string, error) {
	raw, speaker, lang, _, err := synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, speakerGender, targetLang, nativeLang)
	return raw, speaker, lang, err
}

func synthesizeSarvamSpeech(key, text, role, languageCode, sceneID, speakerGender, targetLang, nativeLang string) (audioB64, speaker, lang string, cached bool, err error) {
	raw, speaker, lang, cached, err := synthesizeSarvamSpeechStreamWithCache(key, text, role, languageCode, sceneID, speakerGender, targetLang, nativeLang)
	if err != nil {
		return "", speaker, lang, false, err
	}
	return base64.StdEncoding.EncodeToString(raw), speaker, lang, cached, nil
}

func attachTurnSpeech(key, sceneID, targetLang, nativeLang, clonedVoiceID string, useVoiceClone bool, out *TurnResponse) int {
	var text, role, lang string
	targetSpec := resolveLanguage(targetLang, "en-IN")
	nativeSpec := resolveLanguage(nativeLang, "hi-IN")
	switch out.Mode {
	case "npc":
		text, role, lang = out.NpcReply, "npc", targetSpec.TTSCode
		if sceneID == "learn_skill" || sceneID == "lang_path" {
			lang = nativeSpec.TTSCode
		}
		if out.SpeakerRole != "" {
			role = out.SpeakerRole
		}
	case "hint":
		text, role, lang = out.HintText, "tutor", nativeSpec.TTSCode
	case "tutor", "upgrade", "coach_praise":
		text, role, lang = out.TutorHindi, "tutor", nativeSpec.TTSCode
	default:
		return 0
	}
	if strings.TrimSpace(text) == "" {
		return 0
	}
	if useVoiceClone && strings.TrimSpace(clonedVoiceID) != "" && (out.Mode == "tutor" || out.Mode == "upgrade" || out.Mode == "coach_praise") {
		if clonedRaw, cloneMime, cached, cloneErr := synthesizeSarvamClonedSpeech(key, text, clonedVoiceID, lang); cloneErr == nil {
			out.AudioBase64 = base64.StdEncoding.EncodeToString(clonedRaw)
			out.AudioFormat = "mp3"
			if cloneMime == "audio/wav" {
				out.AudioFormat = "wav"
			}
			out.AudioMimeType = cloneMime
			out.AudioSpeaker = "voice_twin:" + clonedVoiceID
			out.AudioModel = "sarvam-voice-cloning"
			if cached {
				return 0
			}
			return calcTTSCostPaise(text)
		} else {
			log.Printf("Voice clone turn TTS fallback to bulbul: %v", cloneErr)
		}
	}
	audioB64, speaker, _, cached, err := synthesizeSarvamSpeech(key, text, role, lang, sceneID, out.SpeakerGender, targetLang, nativeLang)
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

	nativeLang := strings.TrimSpace(reqData.NativeLang)
	if nativeLang == "" {
		nativeLang = reqData.CoachLang
	}
	if nativeLang == "" && reqData.Role == "tutor" {
		nativeLang = reqData.LanguageCode
	}
	role := reqData.Role
	if reqData.SpeakerRole != "" && role != "tutor" && role != "clone_preview" {
		role = reqData.SpeakerRole
	}
	vp := pickPersonaVoice(role, reqData.SceneID, reqData.SpeakerGender, reqData.TargetLang, nativeLang)
	speaker := vp.Speaker
	lang := reqData.LanguageCode
	if lang == "" {
		lang = vp.Lang
	}

	if reqData.UseVoiceClone && strings.TrimSpace(reqData.ClonedVoiceID) != "" && (role == "tutor" || role == "clone_preview") {
		if checkSarvamBudget(w, r, calcTTSCostPaise(reqData.Text)) {
			if clonedRaw, cloneMime, cached, cloneErr := synthesizeSarvamClonedSpeech(key, reqData.Text, reqData.ClonedVoiceID, lang); cloneErr == nil {
				if !cached {
					debitSarvamBudget(w, r, calcTTSCostPaise(reqData.Text))
				}
				fmtName := "mp3"
				if cloneMime == "audio/wav" {
					fmtName = "wav"
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"audioBase64": base64.StdEncoding.EncodeToString(clonedRaw),
					"format":      fmtName,
					"mimeType":    cloneMime,
					"engine":      "sarvam",
					"model":       "sarvam-voice-cloning",
					"speaker":     "voice_twin:" + reqData.ClonedVoiceID,
				})
				return
			} else {
				log.Printf("Voice clone /api/tts fallback to bulbul: %v", cloneErr)
			}
		} else {
			return
		}
	}

	cacheKey := fmt.Sprintf("%s|%s|%.2f|%s", speaker, lang, vp.Pitch, strings.TrimSpace(reqData.Text))
	if _, hit := getCachedTTS(cacheKey); !hit {
		if !checkSarvamBudget(w, r, calcTTSCostPaise(reqData.Text)) {
			return
		}
	}

	audioB64, speaker, _, cached, err := synthesizeSarvamSpeech(key, reqData.Text, role, lang, reqData.SceneID, reqData.SpeakerGender, reqData.TargetLang, nativeLang)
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

	nativeLang := strings.TrimSpace(reqData.NativeLang)
	if nativeLang == "" {
		nativeLang = reqData.CoachLang
	}
	if nativeLang == "" && reqData.Role == "tutor" {
		nativeLang = reqData.LanguageCode
	}
	role := reqData.Role
	if reqData.SpeakerRole != "" && role != "tutor" {
		role = reqData.SpeakerRole
	}
	vp := pickPersonaVoice(role, reqData.SceneID, reqData.SpeakerGender, reqData.TargetLang, nativeLang)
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

	// 2. Poll Document AI job status briefly (charge budget only after parse completes)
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

	debitSarvamBudget(w, r, docParseCostPaise)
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
	mux.HandleFunc("/api/topic-brief", handleTopicBrief)
	mux.HandleFunc("/api/voice-clone", handleVoiceClone)
	mux.HandleFunc("/api/gd-turn", handleGDTurn)
	mux.HandleFunc("/api/gd-verdict", handleGDVerdict)
	mux.HandleFunc("/api/playground/presence", handlePlaygroundPresence)
	mux.HandleFunc("/api/playground/bubbles", handlePlaygroundBubbles)
	mux.HandleFunc("/api/playground/bubbles/turns", handlePlaygroundBubbleTurns)
	mux.HandleFunc("/api/playground/leaderboard", handlePlaygroundLeaderboard)
	mux.HandleFunc("/api/vocab-daily", handleVocabDaily)
	mux.HandleFunc("/api/vocab-check", handleVocabCheck)
	mux.HandleFunc("/api/ws", handleRealtimeWS)

	log.Printf("Vartalaap Go server listening on :%s (sarvam=%v)", port, sarvamKey() != "")
	if err := http.ListenAndServe(":"+port, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
