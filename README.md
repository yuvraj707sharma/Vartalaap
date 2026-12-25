# Vartalaap

Vartalaap is a voice-first real-world English speaking simulator and communication gym for Indian learners who can read and understand English, yet freeze up when it is time to speak live.

You pick a skill track, explore an interactive Jaipur neighborhood map (Chai & Café, IT Office Interview, City Park) or Bengaluru Communication Studio (Public Speaking, Debating, Networking), handle unexpected conversational twists out loud, and get instant native-language coaching whenever you hesitate or switch back to your mother tongue.

Built for the **Sarvam Year-End Hackathon** under **Resolution 04: Learn a New Skill**.

- **Live App:** https://vartalaap-tau.vercel.app

## Sarvam AI Stack (6 Products Integrated)

| Product | Model / Endpoint | Role in Vartalaap |
| --- | --- | --- |
| **Saaras** | `saaras:v4` (`POST /speech-to-text`, `wss://api.sarvam.ai/speech-to-text-realtime/ws`, `mode=codemix`) | Transcribes English and Hinglish/regional code-mixed voice attempts accurately |
| **Sarvam Prism** | `sarvam-prism` (`POST /v2/systemone`, `noul` + `choice`) | Scores spoken fluency, composure, and stance contradictions across turns in parallel with dialogue |
| **Sarvam 105B** | `sarvam-105b-conversations` (`POST /v2/chat/completions`) | Generates dynamic scene characters, surprise twists, native-language hints, word-by-word coach breakdowns, and Before/After Report Cards |
| **Bulbul** | `bulbul:v4-flash` (`POST /text-to-speech/stream`, `wss://api.sarvam.ai/text-to-speech/ws`, `mp3`) | Speaks both the English scene character and the native-language coach with distinct regional voices |
| **Mayura (Sarvam Translate)** | `mayura:v1` (`POST /translate`, `mode=modern-colloquial`) | Translates saved difficult English sentences inside the Phrasebook into any supported Indian language |
| **Document AI** | `sarvam-vision-v1` (`POST /doc-ai/v1/job/parse`) | Parses an uploaded resume PDF or study notes photo into a live Feynman Teach-to-Learn & "Catch Me Out" speaking drill |

## Supported Native Coach Languages (10 Indian Languages)

Choose your preferred mentor language directly from the top bar or inside **My Phrasebook**:

- Hindi (`hi-IN`) — `ishita_enhi_companion`
- Bengali (`bn-IN`) — `roopa_bn_conversational`
- Tamil (`ta-IN`) — `nila_ta_customer`
- Telugu (`te-IN`) — `kavitha_te_conversation`
- Marathi (`mr-IN`) — `ishita_mr_conversational`
- Gujarati (`gu-IN`) — `pooja_gu_conversational`
- Kannada (`kn-IN`) — `chaitra_kn_conversation`
- Malayalam (`ml-IN`) — `anagha_ml_companion`
- Punjabi (`pa-IN`) — `anand_pa_conversation`
- Odia (`od-IN` TTS / `or-IN` STT) — `rashmita_or_companion`

## Core Loop

1. **Choose a Skill & Native Coach Language:** Pick Everyday Spoken English (Jaipur Map) or Public Speaking / Debate / Networking (Bengaluru Studio), and set your mentor language.
2. **Enter a Scene & Hold Mic (or Spacebar):** Speak naturally to the Café barista, interviewer, park local, or stage audience.
3. **Dual-Track Coaching When Stuck:** If you hesitate or switch away from English, Track 1 gives a gentle hint first; if you're still stuck, Track 2 pauses the scene and opens your native-language Coach with word-by-word breakdowns and audio.
4. **Solo Repeat & Surprise Twist:** Repeat the line without reading help, then adapt to a randomized mid-conversation curveball (plus optional **Feynman Notes/CV Upload** and **Audio-First** listening mode).
5. **Report Card, Before/After Diff & Leitner Box:** Review clarity, confidence, Sarvam Prism consistency check, and your Before → After phrasing diff; coach-rescued lines auto-enter Box 1 of your spatially anchored Leitner queue.

## Local Setup

### Prerequisites
- **Go 1.24+**
- **Node.js 20+** and `npm`
- A Sarvam AI API key from [indus.sarvam.ai](https://indus.sarvam.ai/key-management)

### 1. Start the Go Backend (`:8080`)
```bash
cd backend
cp .env.example .env
# Add your key to backend/.env:
# SARVAM_API_KEY=sk_...
go run .
```

### 2. Start the Vite + React Frontend (`:5173`)
```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api/*` (including `/api/ws` WebSocket streaming) to `http://localhost:8080`.

## Deployment

### Vercel (Frontend + Go Services)
[`vercel.json`](vercel.json) configures single-origin **Vercel Services** routing (`/api/(.*)` -> `backend/main.go`, `/(.*)` -> `frontend/dist`):
1. Link and add `SARVAM_API_KEY` as a Vercel Secret environment variable (`production`, `preview`).
2. Deploy with `vercel deploy --prod`.

### Optional Standalone Android / ARMv7 Edge Server (Moto C Plus)
To run the real-time WebSocket streaming backend (`wss://` bridge) as a lightweight ~6.7 MB static Go binary on an ARMv7 device without affecting existing services:
```bash
cd backend
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vartalaap-arm7 .
# Copy binary + .env to a separate directory and launch on its own port, e.g. PORT=8090
```
