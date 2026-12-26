package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
)

const voiceCloneCreateCostPaise = 150 // ₹1.50 conservative charge for one saved voice clone

func handleVoiceClone(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodDelete:
		voiceID := strings.TrimSpace(r.URL.Query().Get("voiceId"))
		if voiceID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "voiceId is required"})
			return
		}
		key := sarvamKey()
		if key != "" {
			req, err := http.NewRequest(http.MethodDelete, sarvamBaseURL+"/voices/delete/"+url.PathEscape(voiceID), nil)
			if err == nil {
				req.Header.Set("api-subscription-key", key)
				if resp, doErr := httpClient.Do(req); doErr == nil {
					resp.Body.Close()
				}
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "voiceId": voiceID})
		return

	case http.MethodPost:
		// Continue below
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid audio upload"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "reference audio file is required"})
		return
	}
	defer file.Close()

	audioBytes, err := io.ReadAll(io.LimitReader(file, 15<<20))
	if err != nil || len(audioBytes) < 2000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "please record at least 6–10 seconds of clear audio"})
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		name = "vartalaap-twin"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	lang := strings.TrimSpace(r.FormValue("language"))
	if lang == "" {
		lang = "en-IN"
	}

	key := sarvamKey()
	if key == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"voiceId":  "local-demo-voice",
			"name":     name,
			"language": lang,
			"engine":   "local",
		})
		return
	}

	if !checkSarvamBudget(w, r, voiceCloneCreateCostPaise) {
		return
	}

	cleanName, cleanMIME := cleanAudioFileAndMIME(header.Filename, header.Header.Get("Content-Type"))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, cleanName))
	hdr.Set("Content-Type", cleanMIME)
	part, err := mw.CreatePart(hdr)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to build clone payload"})
		return
	}
	_, _ = part.Write(audioBytes)
	_ = mw.WriteField("name", name)
	_ = mw.WriteField("language", resolveLanguage(lang, "en-IN").TTSCode)
	_ = mw.WriteField("style", "conversational")
	_ = mw.WriteField("remove_background_noise", "true")
	_ = mw.Close()

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/voices/create", &body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Sarvam Voice Cloning unreachable right now"})
		return
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if resp.StatusCode >= 300 {
		log.Printf("Sarvam /voices/create error %d: %s", resp.StatusCode, string(raw))
		writeJSON(w, resp.StatusCode, map[string]string{"error": fmt.Sprintf("Voice clone failed (%d): try a clearer 10s WAV recording", resp.StatusCode)})
		return
	}

	var parsed struct {
		VoiceID string `json:"voice_id"`
		Data    struct {
			VoiceID string `json:"voice_id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &parsed)
	voiceID := strings.TrimSpace(parsed.VoiceID)
	if voiceID == "" {
		voiceID = strings.TrimSpace(parsed.Data.VoiceID)
	}
	if voiceID == "" {
		log.Printf("Sarvam /voices/create missing voice_id: %s", string(raw))
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Voice clone response missing voice_id"})
		return
	}

	debitSarvamBudget(w, r, voiceCloneCreateCostPaise)
	writeJSON(w, http.StatusOK, map[string]any{
		"voiceId":  voiceID,
		"name":     name,
		"language": lang,
		"engine":   "sarvam",
		"model":    "sarvam-voice-cloning",
	})
}

func synthesizeSarvamClonedSpeech(key, text, voiceID, languageCode string) (audioBytes []byte, mimeType string, cached bool, err error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.TrimSpace(voiceID) == "" || key == "" {
		return nil, "", false, fmt.Errorf("missing_clone_params")
	}
	lang := resolveLanguage(languageCode, "en-IN").TTSCode
	cacheKey := fmt.Sprintf("clone|%s|%s|%s", voiceID, lang, trimmed)
	if len([]rune(trimmed)) <= 180 {
		if entry, ok := getCachedTTS(cacheKey); ok {
			return entry.audio, "audio/mpeg", true, nil
		}
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("voice_id", voiceID)
	_ = mw.WriteField("text", trimmed)
	_ = mw.WriteField("language_code", lang)
	_ = mw.WriteField("output_audio_codec", "mp3")
	_ = mw.WriteField("speech_sample_rate", "22050")
	_ = mw.Close()

	req, err := http.NewRequest(http.MethodPost, sarvamBaseURL+"/voices/clone/stream", &body)
	if err != nil {
		return nil, "", false, err
	}
	req.Header.Set("api-subscription-key", key)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, "", false, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 || len(raw) == 0 {
		return nil, "", false, fmt.Errorf("sarvam_clone_%d", resp.StatusCode)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	outMime := "audio/mpeg"
	audioOut := raw
	if strings.Contains(ct, "application/json") || (len(raw) > 0 && raw[0] == '{') {
		var jsonResp struct {
			Audio string `json:"audio"`
			Data  struct {
				Audio string `json:"audio"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &jsonResp) == nil {
			b64 := jsonResp.Audio
			if b64 == "" {
				b64 = jsonResp.Data.Audio
			}
			if decoded, decErr := base64.StdEncoding.DecodeString(b64); decErr == nil && len(decoded) > 0 {
				audioOut = decoded
				outMime = "audio/wav"
			}
		}
	} else if strings.Contains(ct, "wav") {
		outMime = "audio/wav"
	}

	if len([]rune(trimmed)) <= 180 {
		putCachedTTS(cacheKey, ttsCacheEntry{audio: audioOut, speaker: "clone:" + voiceID, lang: lang})
	}
	return audioOut, outMime, false, nil
}
