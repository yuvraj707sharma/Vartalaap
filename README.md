# Vartalaap

Vartalaap is a multilingual, voice-first real-world communication & skill simulator for Indian learners. Pick your **mother tongue** and **target practice language** (across 11 languages including English, Hindi, Bengali, Tamil, Telugu, Marathi, Gujarati, Kannada, Malayalam, Punjabi, and Odia), practice inside 3D Jaipur situations, step onto a custom-topic Public Speaking Stage or multi-voice Debate Arena grounded in live Wikipedia/Google News facts, or learn any concept from a Desi kid-to-kid ELI5 buddy.

Built for the **Sarvam Year-End Hackathon** under **Resolution 04: Learn a New Skill**.

- **Live App:** https://vartalaap-tau.vercel.app

## What's New in Vartalaap 2.0

1. **3-Step Onboarding & Any-to-Any Language Pair:** Set your **Name**, **Mother Tongue** (`nativeLang`), and **Target Speaking Language** (`targetLang`) on first launch—or update them anytime in the **Profile** tab (`HI → EN`, `EN → HI`, `TA → HI`, etc.). NPCs, debaters, study buddies, and your AI Coach greet and address you personally by name.
2. **Unified Warm Cream & Terracotta Bento Skill Hub:** Mobile-first (`360px+` bottom thumb navigation) and desktop-ready (`>= 960px` sidebar rail + split-view stage):
   - **Everyday Situations (Jaipur 3D Map):** Practice real-life scenarios in **Chai & Café**, **IT Office**, and **City Park** with dynamic twists in your chosen `targetLang`.
   - **Public Speaking Stage:** Enter or speak any topic, toggle synthesized Web Audio auditorium crowd ambience, inspect live Wikipedia/News bullets, and field realistic audience Q&A.
   - **Live Debate Arena:** Launches with a live 3-speaker opening panel (*Ananya · Moderator*, *Rohan · Pro-Motion*, *Meera · Counter-Debater*) plus automatic follow-ups if you stay quiet, while Sarvam Prism tracks composure and stance consistency.
   - **Learn Any New Skill (Desi ELI5 Buddy + Visual Flow + MCQs):** Understand any topic in your mother tongue via relatable Indian analogies (*Aloo ke Parathe*, *Chole Bhature*, *Chai Tapri*, *Gully Cricket*), an **interactive 3-step animated concept diagram** + Wikipedia thumbnail, and **clickable MCQ checkpoints** inside the feed.
3. **Human Word-by-Word Coach Rehearsal Loop:** When stuck, the Coach explains what was asked, lets you **practice the reply word-by-word with the Coach first** (highlighting exact missed words or praising you by name), and unlocks solo reply back to the room once you nail it.
4. **Opt-In Fluent Voice Twin & Saved Phrases:** Record a 10-second `.wav` sample in **Profile** to hear AI Coach guidance and phrase previews in your own cloned voice via **Sarvam Instant Voice Cloning** (falling back automatically to `bulbul:v4-flash`), and review rescued phrases inside **Saved Phrases**.
5. **Real-Time Web Grounding (`POST /api/topic-brief`):** Concurrently fetches Wikipedia summaries/thumbnails and Google News RSS headlines in Go (`backend/research.go`) with zero extra API keys.

## Sarvam AI Stack (7 Products & Token Factory Models Integrated)

| Product | Model / Endpoint | Role in Vartalaap |
| --- | --- | --- |
| **Token Factory · Sarvam 105B** | `sarvam-105b-conversations` (`POST /v2/chat/completions`, `response_format=json_object`) | Powers multi-turn dialogue, 3-speaker Debate openings, visual flow diagrams, Desi ELI5 MCQs, Coach rehearsal evaluation, and Report Cards |
| **Token Factory · Sarvam Prism** | `sarvam-prism` (`POST /v2/systemone`, `noul` + `choice`) | Computes composure %, fluency gates, and debate stance contradictions in parallel with dialogue |
| **Saaras** | `saaras:v4` (`POST /speech-to-text`, `wss://api.sarvam.ai/speech-to-text-realtime/ws`, `mode=codemix`) | Transcribes target speech and regional code-mixed voice attempts in real time |
| **Bulbul** | `bulbul:v4-flash` (`POST /text-to-speech/stream`, `wss://api.sarvam.ai/text-to-speech/ws`, `mp3`) | Speaks with persona- & gender-matched regional voices across all 11 languages |
| **Instant Voice Cloning** | `/voices/create` & `/voices/clone/stream` | Optional **My Fluent Voice Twin** letting learners hear AI Coach prompts & target phrases in their own cloned voice |
| **Mayura (Sarvam Translate)** | `mayura:v1` (`POST /translate`, `mode=modern-colloquial`) | Translates saved phrases inside the **Saved Phrases** drawer across Indian languages |
| **Document AI** | `sarvam-vision-v1` (`POST /doc-ai/v1/job/parse`) | Parses uploaded PDFs or study notes photos into a live Feynman Teach Mode session |

## Supported Languages & Persona Voices (`bulbul:v4-flash`)

Every language works both as your **Mother Tongue (Coach & Desi ELI5 Buddy)** and as your **Target Practice Language**, with distinct male and female Bulbul speakers:

| Language | Code | Coach Voice | Male NPC Voice | Female NPC Voice |
| --- | --- | --- | --- | --- |
| **English** | `en-IN` | `aparna_en_edtech` | `dev_en_conversational` / `sunny_en_social` / `shubh_en_ads` | `simran_en_sales` / `ishita_en_social` / `aparna_en_edtech` / `ritu_en_reels` |
| **Hindi** | `hi-IN` | `ishita_enhi_companion` | `shubh_hi_customer` | `aparna_hi_customer` |
| **Bengali** | `bn-IN` | `roopa_bn_conversational` | `arnab_bn_conversation` | `roopa_bn_conversational` |
| **Tamil** | `ta-IN` | `nila_ta_customer` | `aravind_ta_ads` | `nila_ta_customer` |
| **Telugu** | `te-IN` | `kavitha_te_conversation` | `tarun_te_narration` | `kavitha_te_conversation` |
| **Marathi** | `mr-IN` | `ishita_mr_conversational` | `nilesh_mr_conversation` | `ishita_mr_conversational` |
| **Gujarati** | `gu-IN` | `pooja_gu_conversational` | `bhavik_gu_conversation` | `pooja_gu_conversational` |
| **Kannada** | `kn-IN` | `chaitra_kn_conversation` | `chetan_kn_conversation` | `chaitra_kn_conversation` |
| **Malayalam** | `ml-IN` | `anagha_ml_companion` | `midhun_ml_companion` | `anagha_ml_companion` |
| **Punjabi** | `pa-IN` | `anand_pa_conversation` | `anand_pa_conversation` | `harpreet_pa_narration` |
| **Odia** | `od-IN` (`or-IN` STT) | `rashmita_or_companion` | `debasish_or_narration` | `rashmita_or_companion` |

## Architecture & Project Structure

- `backend/main.go` — Go REST API (`/api/turn`, `/api/voice-turn`, `/api/stt`, `/api/tts`, `/api/tts/stream`, `/api/translate`, `/api/doc-parse`, `/api/usage`), Coach word-by-word rehearsal, and Token Factory orchestration
- `backend/research.go` — Concurrent Wikipedia + Google News RSS grounding, 3-speaker Debate panels, starter MCQs, and visual analogy flows (`POST /api/topic-brief`)
- `backend/voice_clone.go` & `frontend/src/utils/wavRecorder.js` — Browser 16kHz PCM WAV capture + `/api/voice-clone` integration with Sarvam Instant Voice Cloning
- `backend/realtime_ws.go` — Full-duplex WebSocket voice bridge (`/api/ws`) streaming mic PCM to Saaras v4 and streaming Bulbul / cloned audio chunks back
- `backend/budget.go` — Per-user ₹20.00 (`USER_BUDGET_PAISE`) daily signed-cookie & IP usage guard (~5 min across all 4 modules)
- `frontend/src/components/OnboardingFlow.jsx` & `SkillHub.jsx` — 3-step onboarding, Bento Hub, Profile editor, and Voice Twin setup
- `frontend/src/components/TopicPickerModal.jsx` — Voice/text custom topic launcher with live grounding fetch
- `frontend/src/components/ConversationScene.jsx`, `SceneStageVisual.jsx` & `utils/ambience.js` — Live stage, interactive concept board, clickable MCQs, Consequence Meter, timer, Coach rehearsal loop, Web Audio ambience, and Report Card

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

### 3. Run Tests & Production Build
```bash
cd backend && go test -count=1 -v ./...
cd ../frontend && npm run build
```

## Deployment

### Vercel (Frontend + Go Services)
[`vercel.json`](vercel.json) configures single-origin **Vercel Services** routing (`/api/(.*)` -> `backend/main.go`, `/(.*)` -> `frontend/dist`):
1. Link and add `SARVAM_API_KEY` as a Vercel Secret environment variable (`production`, `preview`).
2. Deploy with `vercel deploy --prod`.

### Optional Standalone Android / ARMv7 Edge Server (Moto C Plus)
To run the Go + WebSocket streaming backend as a standalone static ARMv7 binary alongside existing services on a phone:
```bash
cd backend
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vartalaap-arm7 .
```
