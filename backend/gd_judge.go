package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type GDHistoryMsg struct {
	Speaker string `json:"speaker"`
	Role    string `json:"role"`
	Text    string `json:"text"`
}

type GDTurnRequest struct {
	BubbleID           string         `json:"bubbleId"`
	GuestID            string         `json:"guestId,omitempty"`
	City               string         `json:"city"`
	Topic              string         `json:"topic"`
	TargetLang         string         `json:"targetLang"`
	NativeLang         string         `json:"nativeLang"`
	SpeakerName        string         `json:"speakerName"`
	FlagWords          []string       `json:"flagWords"`
	MaxStrikes         int            `json:"maxStrikes"`
	CurrentStrikes     int            `json:"currentStrikes"`
	History            []GDHistoryMsg `json:"history"`
	AIPeersEnabled     bool           `json:"aiPeersEnabled"`
	UserText           string         `json:"userText"`
	FallbackTranscript string         `json:"fallbackTranscript,omitempty"`
	IncludeAudio       bool           `json:"includeAudio"`
}

type GDBreakdown struct {
	Substance int `json:"substance"`
	Fluency   int `json:"fluency"`
	Etiquette int `json:"etiquette"`
}

type GDTurnResponse struct {
	Flagged       bool        `json:"flagged"`
	FlagReason    string      `json:"flagReason,omitempty"`
	MatchedWord   string      `json:"matchedWord,omitempty"`
	NextStrikes   int         `json:"nextStrikes"`
	Kicked        bool        `json:"kicked"`
	Transcript    string      `json:"transcript"`
	CoachNote     string      `json:"coachNote,omitempty"`
	PointsAwarded int         `json:"pointsAwarded"`
	Breakdown     GDBreakdown `json:"breakdown"`
	JudgeNote     string      `json:"judgeNote,omitempty"`
	AIPeerReply   string      `json:"aiPeerReply,omitempty"`
	AIPeerName    string      `json:"aiPeerName,omitempty"`
	AIPeerGender  string      `json:"aiPeerGender,omitempty"`
	AudioBase64   string      `json:"audioBase64,omitempty"`
	AudioMimeType string      `json:"audioMimeType,omitempty"`
	AudioSpeaker  string      `json:"audioSpeaker,omitempty"`
	Engine        string      `json:"engine"`
}

type GDParticipant struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type GDVerdictRequest struct {
	BubbleID     string          `json:"bubbleId"`
	GuestID      string          `json:"guestId,omitempty"`
	City         string          `json:"city"`
	Topic        string          `json:"topic"`
	SpeakerName  string          `json:"speakerName"`
	Participants []GDParticipant `json:"participants"`
	History      []GDHistoryMsg  `json:"history"`
}

type GDVerdictResponse struct {
	TopSpeaker       string `json:"topSpeaker"`
	Summary          string `json:"summary"`
	PersonalStrength string `json:"personalStrength"`
	NextFocus        string `json:"nextFocus"`
	BonusPoints      int    `json:"bonusPoints"`
	Engine           string `json:"engine"`
}

var gdPeerCast = []struct {
	Name   string
	Gender string
	Vibe   string
}{
	{Name: "Aarav", Gender: "male", Vibe: "sharp analytical thinker who likes concrete data"},
	{Name: "Kavya", Gender: "female", Vibe: "warm yet assertive debater who asks crisp follow-up questions"},
	{Name: "Kabir", Gender: "male", Vibe: "practical startup realist who weighs pros and cons"},
	{Name: "Ananya", Gender: "female", Vibe: "empathetic communicator who brings human examples"},
}

var defaultToxicWords = []string{
	"idiot", "stupid", "moron", "shut up", "bakwas", "chutiya", "gandu", "bsdk", "mc", "bc", "loser", "trash",
}

func matchFlagWordFast(text string, hostFlags []string) (bool, string, string) {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false, "", ""
	}
	// Strip basic punctuation so padded tokens still match cleanly
	replacer := strings.NewReplacer(",", " ", ".", " ", "!", " ", "?", " ", "\"", " ", "'", " ", ":", " ", ";", " ")
	normalized := " " + strings.Join(strings.Fields(replacer.Replace(lower)), " ") + " "

	for _, raw := range hostFlags {
		fw := strings.ToLower(strings.TrimSpace(raw))
		if fw == "" {
			continue
		}
		if strings.Contains(fw, " ") {
			if strings.Contains(normalized, " "+fw+" ") || strings.Contains(lower, fw) {
				return true, fw, "Used host-banned phrase \"" + raw + "\""
			}
			continue
		}
		if strings.Contains(normalized, " "+fw+" ") {
			return true, fw, "Used host-banned word \"" + raw + "\""
		}
	}

	for _, tox := range defaultToxicWords {
		if strings.Contains(normalized, " "+tox+" ") {
			return true, tox, "Detected disrespectful/abusive phrasing (\"" + tox + "\")"
		}
	}
	return false, "", ""
}

func checkGDPrism(key, text, topic string, flagWords []string) (flagged bool, reason string, clarity int, spam bool, ok bool) {
	if key == "" || strings.TrimSpace(text) == "" {
		return false, "", 7, false, false
	}
	systemPrompt := fmt.Sprintf(
		"You are an objective AI Group Discussion Moderator & Etiquette Judge.\nTopic: %q\nHost-banned words/concepts (including Hinglish or transliterated variants): %v\nEvaluate ONLY the speaker's latest turn for:\n1) banned_or_toxic: true if it matches a banned word/concept, insults anyone, or is abusive.\n2) off_topic_spam: true if completely unrelated spam or gibberish.\n3) clarity_high: true if the argument is coherent and understandable.",
		topic, flagWords,
	)
	payload := map[string]any{
		"model": "sarvam-prism",
		"messages": []map[string]any{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": text},
		},
		"output_schema": map[string]any{
			"banned_or_toxic": map[string]any{
				"type":        "noul",
				"description": "Whether the utterance contains a host-banned word/concept or abusive insult",
			},
			"off_topic_spam": map[string]any{
				"type":        "noul",
				"description": "Whether the utterance is gibberish or totally off-topic spam",
			},
			"argument_quality": map[string]any{
				"type":        "choice",
				"choices":     []string{"strong_clear", "decent_relevant", "weak_fragment"},
				"description": "Quality of the speaker's contribution to the GD",
			},
		},
	}
	raw, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, sarvamBaseURL+"/v2/systemone", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-subscription-key", key)
	resp, err := httpClient.Do(req)
	if err != nil {
		return false, "", 7, false, false
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return false, "", 7, false, false
	}
	var out struct {
		Answers struct {
			BannedOrToxic *struct {
				Noul float64 `json:"noul"`
			} `json:"banned_or_toxic"`
			OffTopicSpam *struct {
				Noul float64 `json:"noul"`
			} `json:"off_topic_spam"`
			ArgumentQuality *struct {
				Choice string `json:"choice"`
			} `json:"argument_quality"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return false, "", 7, false, false
	}
	c := 7
	if out.Answers.ArgumentQuality != nil {
		switch out.Answers.ArgumentQuality.Choice {
		case "strong_clear":
			c = 9
		case "decent_relevant":
			c = 7
		case "weak_fragment":
			c = 4
		}
	}
	if out.Answers.BannedOrToxic != nil && out.Answers.BannedOrToxic.Noul >= 0.72 {
		return true, "Flagged by Sarvam Prism safety/banned-concept guard", c, false, true
	}
	isSpam := out.Answers.OffTopicSpam != nil && out.Answers.OffTopicSpam.Noul >= 0.80
	return false, "", c, isSpam, true
}

func evaluateGDTurnLogic(key string, req GDTurnRequest) GDTurnResponse {
	transcript := strings.TrimSpace(req.UserText)
	if transcript == "" {
		transcript = strings.TrimSpace(req.FallbackTranscript)
	}
	maxStrikes := req.MaxStrikes
	if maxStrikes <= 0 {
		maxStrikes = 2
	}
	nativeSpec := resolveLanguage(req.NativeLang, "hi-IN")
	targetSpec := resolveLanguage(req.TargetLang, "en-IN")
	speakerName := strings.TrimSpace(req.SpeakerName)
	if speakerName == "" {
		speakerName = "You"
	}

	// 1. Run deterministic Flag-Word match & Sarvam Prism check in parallel
	var fastHit bool
	var fastWord, fastReason string
	var prismFlagged, prismSpam, prismOK bool
	var prismReason string
	var prismClarity int

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		fastHit, fastWord, fastReason = matchFlagWordFast(transcript, req.FlagWords)
	}()
	go func() {
		defer wg.Done()
		prismFlagged, prismReason, prismClarity, prismSpam, prismOK = checkGDPrism(key, transcript, req.Topic, req.FlagWords)
	}()
	wg.Wait()

	if fastHit || prismFlagged {
		nextStrikes := req.CurrentStrikes + 1
		kicked := nextStrikes >= maxStrikes
		matched := fastWord
		reason := fastReason
		if !fastHit {
			matched = "moderation"
			reason = prismReason
		}
		coachNote := fmt.Sprintf(
			"Strike %d/%d (%s): Avoid %q here. Rephrase politely in %s!",
			nextStrikes, maxStrikes, reason, matched, targetSpec.Name,
		)
		if nativeSpec.Code == "hi-IN" {
			coachNote = fmt.Sprintf(
				"Strike %d/%d (%s): यह शब्द (%q) इस रूम में मना है। अब शांति से %s में अपनी बात रखें!",
				nextStrikes, maxStrikes, reason, matched, targetSpec.Name,
			)
		}
		if kicked {
			coachNote = fmt.Sprintf("Auto-Kicked (%d/%d strikes): %s", nextStrikes, maxStrikes, reason)
		}
		globalPlayground.appendTurn(GDBubbleTurnEntry{
			BubbleID:    req.BubbleID,
			Speaker:     speakerName,
			Role:        "system",
			Text:        coachNote,
			Flagged:     true,
			MatchedWord: matched,
		})
		return GDTurnResponse{
			Flagged:     true,
			FlagReason:  reason,
			MatchedWord: matched,
			NextStrikes: nextStrikes,
			Kicked:      kicked,
			Transcript:  transcript,
			CoachNote:   coachNote,
			Engine:      "sarvam-prism-guard",
		}
	}

	// 2. Clean turn -> AI GD Judge scoring + Optional rotating AI Peer reply
	peer := gdPeerCast[len(req.History)%len(gdPeerCast)]
	resp := GDTurnResponse{
		Flagged:       false,
		NextStrikes:   req.CurrentStrikes,
		Kicked:        false,
		Transcript:    transcript,
		AIPeerName:    peer.Name,
		AIPeerGender:  peer.Gender,
		Engine:        "local-fallback",
		PointsAwarded: 18,
		Breakdown: GDBreakdown{
			Substance: 7,
			Fluency:   7,
			Etiquette: 8,
		},
		JudgeNote: "Clear, respectful contribution — try adding one real example to raise your impact!",
	}

	words := len(strings.Fields(transcript))
	if words >= 18 {
		resp.Breakdown = GDBreakdown{Substance: 9, Fluency: 8, Etiquette: 9}
		resp.PointsAwarded = 28
	} else if words <= 4 || prismSpam {
		resp.Breakdown = GDBreakdown{Substance: 4, Fluency: 5, Etiquette: 7}
		resp.PointsAwarded = 8
	}
	if prismOK && prismClarity > 0 {
		resp.Breakdown.Fluency = prismClarity
	}

	if req.AIPeersEnabled {
		resp.AIPeerReply = fmt.Sprintf(
			"Interesting point, %s! I agree partly on %s, though we should also consider practical execution.",
			speakerName, firstNonEmpty(req.Topic, "this topic"),
		)
	}

	if key != "" && transcript != "" {
		sysPrompt := fmt.Sprintf(`You are an expert AI Group Discussion Judge AND Roommate Coordinator for a live speaking bubble.
Topic: %q (City: %s)
Target speaking language: %s (%s)
Latest speaker: %s
Latest point: %q

Evaluate the latest point strictly & honestly using this rubric:
- Anchors: Vague generic claims without a reason or example (e.g. "AI is good because it helps people") MUST score substance 3-4 and pointsAwarded 8-12. Concrete solutions, trade-offs, or mechanism reasoning (even with minor grammar slips like "Instead of ban, colleges should grade...") MUST score substance 8-9 and pointsAwarded 24-32!
- substance (0-10): strength of reasoning, trade-offs, or concrete mechanism
- fluency (0-10): flow & clarity in %s
- etiquette (0-10): polite, inclusive GD tone
- pointsAwarded (5-35): calibrated to the anchors above
- judgeNote: ONE crisp coaching note (max 16 words). If the turn rambled or the grammar broke, say one upgrade only ("Say X instead of Y"). Never say great job when the point was vague or messy.
%s
Return ONLY valid JSON:
{"substance":8,"fluency":8,"etiquette":9,"pointsAwarded":25,"judgeNote":"...","aiPeerReply":"..."}`,
			req.Topic, normalizeCity(req.City),
			targetSpec.Name, targetSpec.TTSCode,
			speakerName, transcript, targetSpec.Name,
			func() string {
				if req.AIPeersEnabled {
					return fmt.Sprintf("- aiPeerReply: Write a natural 1-2 sentence conversational reaction (<= 30 words) from roommate %s (%s, %s) directly responding to %s in %s. NEVER invent fake statistics or made-up percentages, and NEVER mention being an AI.", peer.Name, peer.Gender, peer.Vibe, speakerName, targetSpec.Name)
				}
				return `- aiPeerReply: ""`
			}(),
		)

		chatHistory := []map[string]string{{"role": "system", "content": sysPrompt}}
		startIdx := 0
		if len(req.History) > 6 {
			startIdx = len(req.History) - 6
		}
		for _, h := range req.History[startIdx:] {
			chatHistory = append(chatHistory, map[string]string{
				"role":    "user",
				"content": fmt.Sprintf("%s: %s", h.Speaker, h.Text),
			})
		}
		chatHistory = append(chatHistory, map[string]string{
			"role":    "user",
			"content": fmt.Sprintf("Evaluate ONLY %s's LATEST point %q (NOT older history lines) and generate peer reply now.", speakerName, transcript),
		})

		if rawOut, err := callSarvamChat(key, chatHistory, 420); err == nil {
			var parsed struct {
				Substance     int    `json:"substance"`
				Fluency       int    `json:"fluency"`
				Etiquette     int    `json:"etiquette"`
				PointsAwarded int    `json:"pointsAwarded"`
				JudgeNote     string `json:"judgeNote"`
				AIPeerReply   string `json:"aiPeerReply"`
			}
			if json.Unmarshal([]byte(extractJSONObject(rawOut)), &parsed) == nil && parsed.JudgeNote != "" {
				resp.Engine = "sarvam"
				if parsed.Substance > 0 {
					resp.Breakdown.Substance = clampScore(parsed.Substance, 10)
				}
				if parsed.Fluency > 0 {
					resp.Breakdown.Fluency = clampScore(parsed.Fluency, 10)
				}
				if parsed.Etiquette > 0 {
					resp.Breakdown.Etiquette = clampScore(parsed.Etiquette, 10)
				}
				if parsed.PointsAwarded >= 5 && parsed.PointsAwarded <= 35 {
					resp.PointsAwarded = parsed.PointsAwarded
				} else {
					resp.PointsAwarded = resp.Breakdown.Substance + resp.Breakdown.Fluency + resp.Breakdown.Etiquette
				}
				resp.JudgeNote = parsed.JudgeNote
				if req.AIPeersEnabled && strings.TrimSpace(parsed.AIPeerReply) != "" {
					resp.AIPeerReply = strings.TrimSpace(parsed.AIPeerReply)
				}
			}
		}
	}

	// Credit user score & store turn history in built-in Playground store
	globalPlayground.addGDPoints(req.GuestID, speakerName, req.City, resp.PointsAwarded)
	globalPlayground.appendTurn(GDBubbleTurnEntry{
		BubbleID:      req.BubbleID,
		Speaker:       speakerName,
		Role:          "user",
		Text:          transcript,
		PointsAwarded: resp.PointsAwarded,
		JudgeNote:     resp.JudgeNote,
	})
	if req.AIPeersEnabled && resp.AIPeerReply != "" {
		globalPlayground.appendTurn(GDBubbleTurnEntry{
			BubbleID:  req.BubbleID,
			Speaker:   resp.AIPeerName,
			Role:      "peer",
			Gender:    resp.AIPeerGender,
			Text:      resp.AIPeerReply,
			CreatedAt: time.Now().UnixMilli() + 5,
		})
	}

	// Synthesize AI Roommate audio if requested
	if req.IncludeAudio && key != "" && req.AIPeersEnabled && resp.AIPeerReply != "" {
		audioB64, speaker, _, _, ttsErr := synthesizeSarvamSpeech(
			key, resp.AIPeerReply, "opponent_1", targetSpec.TTSCode, "debate", resp.AIPeerGender, req.TargetLang, req.NativeLang,
		)
		if ttsErr == nil && audioB64 != "" {
			resp.AudioBase64 = audioB64
			resp.AudioMimeType = "audio/mpeg"
			resp.AudioSpeaker = speaker
		}
	}

	return resp
}

func handleGDTurn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !checkSarvamBudget(w, r, 6) {
		return
	}

	var req GDTurnRequest
	var audioBytes []byte
	var audioName, audioMime string

	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(12 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart payload"})
			return
		}
		rawPayload := r.FormValue("payload")
		if rawPayload != "" {
			_ = json.Unmarshal([]byte(rawPayload), &req)
		}
		if fh, hdr, err := r.FormFile("file"); err == nil {
			defer fh.Close()
			audioBytes, _ = io.ReadAll(io.LimitReader(fh, 10<<20))
			audioName = hdr.Filename
			audioMime = hdr.Header.Get("Content-Type")
		}
	} else {
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<18)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json payload"})
			return
		}
	}

	key := sarvamKey()
	usedCost := 0
	if len(audioBytes) > 400 && key != "" {
		if sttText, _, sttErr := transcribeSarvamAudio(key, audioBytes, audioName, audioMime); sttErr == nil && strings.TrimSpace(sttText) != "" {
			req.UserText = sttText
			usedCost += calcSTTCostPaise(len(audioBytes))
		}
	}

	resp := evaluateGDTurnLogic(key, req)
	if resp.Engine != "local-fallback" {
		usedCost += 7
	}
	if resp.AudioBase64 != "" {
		usedCost += calcTTSCostPaise(resp.AIPeerReply)
	}
	if usedCost > 0 {
		debitSarvamBudget(w, r, usedCost)
	}

	writeJSON(w, http.StatusOK, resp)
}

func handleGDVerdict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !checkSarvamBudget(w, r, 7) {
		return
	}

	var req GDVerdictRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<18)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid verdict payload"})
		return
	}

	topSpeaker := firstNonEmpty(req.SpeakerName, "You")
	topPts := -1
	for _, p := range req.Participants {
		if p.Points > topPts {
			topPts = p.Points
			topSpeaker = p.Name
		}
	}

	out := GDVerdictResponse{
		TopSpeaker:       topSpeaker,
		Summary:          fmt.Sprintf("Lively discussion on %s! %s led the table with clear structured points.", firstNonEmpty(req.Topic, "this topic"), topSpeaker),
		PersonalStrength: "You stayed respectful under pressure and kept your ideas clear.",
		NextFocus:        "Back your opening claim with one concrete real-world number or story.",
		BonusPoints:      25,
		Engine:           "local-fallback",
	}

	key := sarvamKey()
	if key != "" && len(req.History) > 0 {
		sys := fmt.Sprintf(`You are the Chief AI Judge concluding a City Playground Group Discussion in %s.
Topic: %q
Top scorer on points: %s (%d pts)
Focus learner: %s
Return ONLY valid JSON:
{"topSpeaker":"...","summary":"1-2 crisp sentences","personalStrength":"1 concise sentence","nextFocus":"1 actionable tip","bonusPoints":30}`,
			normalizeCity(req.City), req.Topic, topSpeaker, topPts, req.SpeakerName)
		histText := ""
		for _, h := range req.History {
			histText += fmt.Sprintf("%s: %s\n", h.Speaker, h.Text)
		}
		if raw, err := callSarvamChat(key, []map[string]string{{"role": "system", "content": sys}, {"role": "user", "content": histText}}, 380); err == nil {
			var parsed GDVerdictResponse
			if json.Unmarshal([]byte(extractJSONObject(raw)), &parsed) == nil && parsed.Summary != "" {
				out = parsed
				out.Engine = "sarvam"
				if out.BonusPoints <= 0 || out.BonusPoints > 60 {
					out.BonusPoints = 30
				}
				debitSarvamBudget(w, r, 7)
			}
		}
	}

	globalPlayground.addGDPoints(req.GuestID, req.SpeakerName, req.City, out.BonusPoints)
	writeJSON(w, http.StatusOK, out)
}

func clampScore(val, maxVal int) int {
	if val < 0 {
		return 0
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
