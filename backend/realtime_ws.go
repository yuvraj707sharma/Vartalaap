package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  8192,
	WriteBufferSize: 8192,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func newSarvamWSDialer() *websocket.Dialer {
	dialFn, tlsCfg := buildAndroidSafeNetwork()
	d := &websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
		TLSClientConfig:  tlsCfg,
	}
	if dialFn != nil {
		d.NetDialContext = dialFn
	}
	return d
}

type wsClientMsg struct {
	Type     string          `json:"type"`
	SceneID  string          `json:"sceneId,omitempty"`
	Language string          `json:"language,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

type sttSession struct {
	conn       *websocket.Conn
	mu         sync.Mutex
	latestText string
	finalText  string
	finalCh    chan struct{}
	closed     bool
}

func openSarvamSTTSession(key, langCode string) (*sttSession, error) {
	if langCode == "" {
		langCode = "en-IN"
	}
	u, _ := url.Parse("wss://api.sarvam.ai/speech-to-text-realtime/ws")
	q := u.Query()
	q.Set("model", "saaras:v4")
	q.Set("mode", "codemix")
	q.Set("language_code", langCode)
	q.Set("encoding", "linear16")
	q.Set("sample_rate", "16000")
	q.Set("stream_type", "fast")
	q.Set("endpointing", "manual")
	u.RawQuery = q.Encode()

	hdr := http.Header{}
	hdr.Set("api-subscription-key", key)

	conn, _, err := newSarvamWSDialer().Dial(u.String(), hdr)
	if err != nil {
		return nil, err
	}

	s := &sttSession{
		conn:    conn,
		finalCh: make(chan struct{}),
	}
	return s, nil
}

func (s *sttSession) runReader(emit func(any)) {
	defer func() {
		s.mu.Lock()
		if !s.closed {
			s.closed = true
			close(s.finalCh)
		}
		s.mu.Unlock()
	}()

	for {
		_, msg, err := s.conn.ReadMessage()
		if err != nil {
			return
		}
		var ev struct {
			Event      string `json:"event"`
			Transcript string `json:"transcript"`
			Message    string `json:"message"`
		}
		if err := json.Unmarshal(msg, &ev); err != nil {
			continue
		}
		switch ev.Event {
		case "transcript.partial":
			t := strings.TrimSpace(ev.Transcript)
			if t != "" {
				s.mu.Lock()
				s.latestText = t
				s.mu.Unlock()
				emit(map[string]any{
					"type":       "partial",
					"transcript": t,
				})
			}
		case "transcript.final":
			t := strings.TrimSpace(ev.Transcript)
			s.mu.Lock()
			if t != "" {
				s.finalText = t
				s.latestText = t
			}
			if !s.closed {
				s.closed = true
				close(s.finalCh)
			}
			s.mu.Unlock()
			return
		case "error":
			log.Printf("Sarvam STT WS error event: %s", ev.Message)
		}
	}
}

func (s *sttSession) writeAudio(pcm []byte) {
	if len(pcm) == 0 {
		return
	}
	_ = s.conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
	_ = s.conn.WriteMessage(websocket.BinaryMessage, pcm)
}

func (s *sttSession) flushAndRead(timeout time.Duration) string {
	_ = s.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_ = s.conn.WriteJSON(map[string]string{"event": "flush"})

	select {
	case <-s.finalCh:
	case <-time.After(timeout):
	}

	s.mu.Lock()
	out := s.finalText
	if out == "" {
		out = s.latestText
	}
	s.mu.Unlock()
	_ = s.conn.Close()
	return strings.TrimSpace(out)
}

func (s *sttSession) close() {
	_ = s.conn.Close()
}

func dialSarvamTTSWS(key string) (*websocket.Conn, error) {
	hdr := http.Header{}
	hdr.Set("api-subscription-key", key)
	ttsURL := "wss://api.sarvam.ai/text-to-speech/ws?model=bulbul:v4-flash&send_completion_event=true"
	conn, _, err := newSarvamWSDialer().Dial(ttsURL, hdr)
	return conn, err
}

func streamSarvamTTSWS(ctx context.Context, key, text, role, langCode, sceneID, speakerGender, targetLang, nativeLang string, preDialed *websocket.Conn, emit func(any)) bool {
	if strings.TrimSpace(text) == "" || key == "" {
		if preDialed != nil {
			_ = preDialed.Close()
		}
		return false
	}

	vp := pickPersonaVoice(role, sceneID, speakerGender, targetLang, nativeLang)
	speaker, defaultLang, pace, pitch := vp.Speaker, vp.Lang, vp.Pace, vp.Pitch
	lang := langCode
	if lang == "" {
		lang = defaultLang
	}

	conn := preDialed
	if conn == nil {
		var err error
		conn, err = dialSarvamTTSWS(key)
		if err != nil {
			log.Printf("Sarvam TTS WS dial error: %v", err)
			return false
		}
	}
	defer conn.Close()

	_ = conn.WriteJSON(map[string]any{
		"type": "config",
		"data": map[string]any{
			"language_code":        lang,
			"speaker":              speaker,
			"speech_sample_rate":   22050,
			"output_audio_codec":   "mp3",
			"pace":                 pace,
			"pitch":                pitch,
			"enable_preprocessing": true,
		},
	})
	_ = conn.WriteJSON(map[string]any{
		"type": "text",
		"data": map[string]any{"text": text},
	})
	_ = conn.WriteJSON(map[string]any{"type": "flush"})

	emit(map[string]any{
		"type":     "audio_start",
		"mimeType": "audio/mpeg",
		"speaker":  speaker,
		"model":    "bulbul:v4-flash",
	})

	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	sentAny := false
	for {
		if ctx.Err() != nil {
			return sentAny
		}
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return sentAny
		}
		var frame struct {
			Type string `json:"type"`
			Data struct {
				Audio     string `json:"audio"`
				EventType string `json:"event_type"`
			} `json:"data"`
		}
		if err := json.Unmarshal(msg, &frame); err != nil {
			continue
		}
		if frame.Type == "audio" && frame.Data.Audio != "" {
			sentAny = true
			emit(map[string]any{
				"type":     "audio_chunk",
				"audio":    frame.Data.Audio,
				"mimeType": "audio/mpeg",
			})
		} else if frame.Type == "event" && frame.Data.EventType == "final" {
			emit(map[string]any{
				"type":     "audio_done",
				"speaker":  speaker,
				"model":    "bulbul:v4-flash",
				"mimeType": "audio/mpeg",
			})
			return sentAny
		}
	}
}

func handleRealtimeWS(w http.ResponseWriter, r *http.Request) {
	clientConn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WS upgrade failed: %v", err)
		return
	}
	defer clientConn.Close()

	var writeMu sync.Mutex
	emit := func(v any) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = clientConn.SetWriteDeadline(time.Now().Add(8 * time.Second))
		_ = clientConn.WriteJSON(v)
	}

	var (
		sttMu           sync.Mutex
		activeSTT       *sttSession
		audioBytesCount int

		turnCancelMu sync.Mutex
		turnCancel   context.CancelFunc
	)

	cancelActiveTurn := func() {
		turnCancelMu.Lock()
		if turnCancel != nil {
			turnCancel()
			turnCancel = nil
		}
		turnCancelMu.Unlock()
	}

	defer func() {
		cancelActiveTurn()
		sttMu.Lock()
		if activeSTT != nil {
			activeSTT.close()
		}
		sttMu.Unlock()
	}()

	key := sarvamKey()
	wsSpent, wsResetAt, wsIP := snapshotUserBudget(r)
	emit(map[string]any{
		"type":             "ready",
		"sarvamConfigured": key != "",
		"spentPaise":       wsSpent,
		"limitPaise":       userBudgetLimitPaise(),
	})

	for {
		msgType, data, err := clientConn.ReadMessage()
		if err != nil {
			return
		}

		if msgType == websocket.BinaryMessage {
			sttMu.Lock()
			sess := activeSTT
			audioBytesCount += len(data)
			sttMu.Unlock()
			if sess != nil {
				sess.writeAudio(data)
			}
			continue
		}

		var msg wsClientMsg
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "cancel":
			cancelActiveTurn()
			sttMu.Lock()
			if activeSTT != nil {
				activeSTT.close()
				activeSTT = nil
			}
			audioBytesCount = 0
			sttMu.Unlock()

		case "start_audio":
			cancelActiveTurn()
			sttMu.Lock()
			if activeSTT != nil {
				activeSTT.close()
				activeSTT = nil
			}
			audioBytesCount = 0
			sttMu.Unlock()

			if key != "" {
				if ok, spent := wsCanSpendPaise(wsIP, wsSpent, 10); !ok {
					limit := userBudgetLimitPaise()
					emit(map[string]any{
						"type":     "quota_exceeded",
						"error":    fmt.Sprintf("Free ₹%.2f demo limit reached for this session so credits stay safe for the live demo.", float64(limit)/100.0),
						"spentInr": math.Round(float64(spent)) / 100.0,
						"limitInr": math.Round(float64(limit)) / 100.0,
					})
					continue
				}
				sttLang := resolveLanguage(msg.Language, "en-IN").STTCode
				sess, err := openSarvamSTTSession(key, sttLang)
				if err != nil {
					log.Printf("Failed to open Sarvam STT WS: %v", err)
				} else {
					sttMu.Lock()
					activeSTT = sess
					sttMu.Unlock()
					go sess.runReader(emit)
				}
			}

		case "end_audio":
			var reqData TurnRequest
			if len(msg.Payload) > 0 {
				_ = json.Unmarshal(msg.Payload, &reqData)
			}

			sttMu.Lock()
			sess := activeSTT
			activeSTT = nil
			bytesSent := audioBytesCount
			audioBytesCount = 0
			sttMu.Unlock()

			cancelActiveTurn()
			ctx, cancel := context.WithCancel(context.Background())
			turnCancelMu.Lock()
			turnCancel = cancel
			turnCancelMu.Unlock()

			go func(ctx context.Context, reqData TurnRequest, sess *sttSession, bytesSent int) {
				start := time.Now()
				transcript := strings.TrimSpace(reqData.UserText)
				if sess != nil {
					if bytesSent >= 3200 {
						if sttText := sess.flushAndRead(700 * time.Millisecond); sttText != "" {
							transcript = sttText
						}
					} else {
						sess.close()
					}
				}
				if transcript == "" {
					transcript = strings.TrimSpace(reqData.FallbackTranscript)
				}
				reqData.UserText = transcript
				reqData.IncludeAudio = false

				emit(map[string]any{
					"type":       "user_transcript",
					"transcript": transcript,
				})

				if ok, spent := wsCanSpendPaise(wsIP, wsSpent, calcSTTCostPaise(bytesSent)+calcTurnBaseCostPaise(reqData)+22); !ok {
					limit := userBudgetLimitPaise()
					emit(map[string]any{
						"type":     "quota_exceeded",
						"error":    fmt.Sprintf("Free ₹%.2f demo limit reached for this session so credits stay safe for the live demo.", float64(limit)/100.0),
						"spentInr": math.Round(float64(spent)) / 100.0,
						"limitInr": math.Round(float64(limit)) / 100.0,
					})
					return
				}

				// Pre-dial TTS WS concurrently while Prism + 105B run so audio starts immediately after text.
				ttsConnCh := make(chan *websocket.Conn, 1)
				if key != "" {
					go func() {
						c, err := dialSarvamTTSWS(key)
						if err != nil {
							ttsConnCh <- nil
							return
						}
						ttsConnCh <- c
					}()
				} else {
					ttsConnCh <- nil
				}

				var out TurnResponse
				wsCost := 0
				if bytesSent >= 3200 {
					wsCost += calcSTTCostPaise(bytesSent)
				}
				if key != "" {
					if res, err := callSarvamTurn(key, reqData); err == nil {
						out = *res
						wsCost += calcTurnBaseCostPaise(reqData)
					} else {
						log.Printf("WS Sarvam turn fallback (%v)", err)
						out = localFallbackTurn(reqData)
					}
				} else {
					out = localFallbackTurn(reqData)
				}
				out.Transcript = transcript
				out.LatencyMs = time.Since(start).Milliseconds()

				if ctx.Err() != nil {
					if c := <-ttsConnCh; c != nil {
						_ = c.Close()
					}
					return
				}

				// Send text response immediately so UI updates before audio completes.
				emit(map[string]any{
					"type": "turn_result",
					"data": out,
				})

				preDialed := <-ttsConnCh
				if key != "" && ctx.Err() == nil {
					nativeCode := strings.TrimSpace(reqData.NativeLang)
					if nativeCode == "" {
						nativeCode = reqData.CoachLang
					}
					targetSpec := resolveLanguage(reqData.TargetLang, "en-IN")
					nativeSpec := resolveLanguage(nativeCode, "hi-IN")
					var spokenText, role, lang string
					if out.Mode == "npc" {
						spokenText, role, lang = out.NpcReply, "npc", targetSpec.TTSCode
						if reqData.SceneID == "learn_skill" || reqData.SceneID == "lang_path" {
							lang = nativeSpec.TTSCode
						}
						if out.SpeakerRole != "" {
							role = out.SpeakerRole
						}
					} else if out.Mode == "hint" {
						spokenText, role, lang = out.HintText, "tutor", nativeSpec.TTSCode
					} else if out.Mode == "tutor" || out.Mode == "upgrade" || out.Mode == "coach_praise" {
						spokenText, role, lang = out.TutorHindi, "tutor", nativeSpec.TTSCode
					}
					if spokenText != "" {
						if reqData.UseVoiceClone && strings.TrimSpace(reqData.ClonedVoiceID) != "" && (out.Mode == "tutor" || out.Mode == "upgrade" || out.Mode == "coach_praise") {
							if clonedRaw, cloneMime, _, cloneErr := synthesizeSarvamClonedSpeech(key, spokenText, reqData.ClonedVoiceID, lang); cloneErr == nil {
								if preDialed != nil {
									_ = preDialed.Close()
								}
								emit(map[string]any{
									"type":     "audio_start",
									"mimeType": cloneMime,
									"speaker":  "voice_twin:" + reqData.ClonedVoiceID,
									"model":    "sarvam-voice-cloning",
								})
								emit(map[string]any{
									"type":  "audio_chunk",
									"audio": base64.StdEncoding.EncodeToString(clonedRaw),
								})
								emit(map[string]any{"type": "audio_done"})
								wsCost += calcTTSCostPaise(spokenText)
								wsSpent = wsDebitPaise(wsIP, wsSpent, wsResetAt, wsCost)
								return
							}
						}
						if streamSarvamTTSWS(ctx, key, spokenText, role, lang, reqData.SceneID, out.SpeakerGender, reqData.TargetLang, nativeCode, preDialed, emit) {
							wsCost += calcTTSCostPaise(spokenText)
						}
						if wsCost > 0 {
							wsSpent = wsDebitPaise(wsIP, wsSpent, wsResetAt, wsCost)
						}
						return
					}
				}
				if wsCost > 0 {
					wsSpent = wsDebitPaise(wsIP, wsSpent, wsResetAt, wsCost)
				}
				if preDialed != nil {
					_ = preDialed.Close()
				}
			}(ctx, reqData, sess, bytesSent)
		}
	}
}
