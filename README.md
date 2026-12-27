# Vartalaap

Vartalaap is a multilingual, voice-first real-world communication & skill simulator for Indian learners. Pick your **mother tongue** and **target practice language** (across 11 languages including English, Hindi, Bengali, Tamil, Telugu, Marathi, Gujarati, Kannada, Malayalam, Punjabi, and Odia), practice inside 3D Jaipur situations, step onto a custom-topic Public Speaking Stage or multi-voice Debate Arena grounded in live Wikipedia/Google News facts, or learn any concept from a Desi kid-to-kid ELI5 buddy.

Built for the **Sarvam Year-End Hackathon** under **Resolution 04: Learn a New Skill**.

- **Live App:** https://vartalaap-tau.vercel.app

## What's New in Vartalaap 2.0

1. **3-Step Onboarding, City Picker & Any-to-Any Language Pair:** Set your **Name**, **City** (popular Indian cities or custom city), **Mother Tongue** (`nativeLang`), and **Target Speaking Language** (`targetLang`) on first launch—or update them anytime in the **Profile** tab (`HI → EN`, `EN → HI`, `TA → HI`, etc.). Optionally link an email in **Profile** to keep your Townhall badge without blocking guest entry.
2. **Unified Warm Cream & Terracotta Bento Skill Hub (98% Lighter WebP Scenes) + Rank Progression:** Mobile-first (`360px+` bottom thumb navigation) and desktop-ready (`>= 960px` sidebar rail + split-view stage), featuring compressed WebP isometric scenes (`223 KB` total across all 4 scenes) and visible Rank Tiers (`Quiet Observer` → `Chai-Tapri Talker` → `Smooth Negotiator` → `Stage Commander` → `Townhall Lead`):
   - **Everyday Situations (Jaipur 3D Map):** Practice real-life scenarios in **Chai & Café**, **IT Office**, and **City Park** with dynamic twists in your chosen `targetLang`.
   - **Public Speaking Stage:** Enter or speak any topic, toggle synthesized Web Audio auditorium crowd ambience, inspect live Wikipedia/News bullets, and field realistic audience Q&A.
   - **Live Debate Arena:** Launches with a live 3-speaker opening panel (*Ananya · Moderator*, *Rohan · Pro-Motion*, *Meera · Counter-Debater*) plus automatic follow-ups if you stay quiet, while Sarvam Prism drives a **50/50 Crowd Tug-of-War (`You vs. Panel`)** meter.
   - **Learn Any New Skill (Desi ELI5 Buddy + Visual Flow + MCQs):** Understand any topic in your mother tongue via relatable Indian analogies (*Aloo ke Parathe*, *Chole Bhature*, *Chai Tapri*, *Gully Cricket*), an **interactive 3-step animated concept diagram** + Wikipedia thumbnail, and **clickable MCQ checkpoints** inside the feed.
   - **City Playground & Townhall:** Switch cities to view live presence (`Online · Offline · Peak IST Hour`), launch **Glowing GD Bubbles** with custom host **Flag Words** and `1` or `2` strike kick policies alongside AI roommates, earn live **AI GD Judge** turn breakdowns (`Substance`, `Fluency`, `Etiquette`), view **Moderation Receipts** on flagged phrases, crown a winner, and climb the **City / Global Townhall Hall of Fame**.
3. **Human Word-by-Word Coach Rehearsal Loop & Micro-Gamification:** Live sessions track **3 Confidence Hearts**, **Flow Combos (`2x`, `3x`)**, floating **XP turn popups**, muteable Web Audio cues, and **1–3★ Report Card Mastery**. When stuck, the Coach explains what was asked, lets you **practice the reply word-by-word with the Coach first** (highlighting exact missed words or praising you by name), and unlocks solo reply back to the room once you nail it.
4. **Opt-In Fluent Voice Twin & Saved Phrases:** Record a 10-second `.wav` sample in **Profile** to hear AI Coach guidance and phrase previews in your own cloned voice via **Sarvam Instant Voice Cloning** (falling back automatically to `bulbul:v4-flash`), and review rescued phrases inside **Saved Phrases**.
5. **Real-Time Web Grounding & Go Social GD Backend:** Concurrently fetches Wikipedia summaries/thumbnails and Google News RSS headlines in Go (`backend/research.go`), while `backend/gd_judge.go` and `backend/playground.go` expose zero-config **City Playground & AI GD Judge** endpoints (`/api/gd-turn`, `/api/gd-verdict`, `/api/playground/*`) with host flag-word strike/auto-kick moderation and a City/Global Townhall leaderboard.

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

## How to Use Vartalaap

1. **Complete 3-Step Onboarding:** Enter your **Name**, pick your **City**, select your **Mother Tongue** (11 options), and choose the **Target Language** you want to speak fluently. You can switch city or languages anytime under **Profile**.
2. **Choose a Practice Mode from the Home Hub:**
   - **Everyday Situations (Jaipur 3D Map):** Tap **Chai & Café**, **IT Office**, or **City Park**, read your goal, hold **Hold to Speak** (or press `Spacebar` on desktop, or switch on **Hands-Free**), and respond to sudden conversational twists.
   - **Public Speaking Stage:** Type or speak any topic (or tap a suggestion) to launch an auditorium session with live Wikipedia/Google News facts, optional **Stage Audio** crowd ambience, and pointed audience Q&A.
   - **Live Debate Arena:** Pick a debate topic; **Ananya · Moderator**, **Rohan · Pro-Motion**, and **Meera · Counter-Debater** kick off the panel live while **Sarvam Prism** updates your **50/50 Crowd Tug-of-War (`You vs. Panel`)**.
   - **Learn Any New Skill:** Enter any concept (e.g., *How UPI works*) to learn through Desi analogies, tap nodes on the animated **3-Step Concept Board**, and answer interactive **MCQ Checkpoints** inside the chat feed.
3. **Word-by-Word AI Coach Rescue:** Whenever you freeze, click **Hint → Ask Coach**, or speak in your mother tongue, the Coach explains what was asked and invites you to **Hold to Practice with Coach** word-by-word before praising you and handing back solo control.
4. **Finish & Grade + Saved Phrases:** Click **Finish & Grade** anytime (or talk through 6+ turns) to receive your **1–3★ Mastery** Report Card (`Before → After`, Consistency Verdict, scores, and Real-Life Mini Task). Coach-rescued and bookmarked lines appear in **Saved Phrases** (`Review Today` / `In 2 Days` / `In 4 Days` / `Mastered`).
5. **City Playground & Townhall:** Switch cities on the **Playground** tab to join a live AI-hosted Glowing Bubble or tap **Create Bubble** with custom host **Flag Words** and `1` or `2` strike kick rules. Speak or type points to earn live AI Judge breakdowns (`Substance`, `Fluency`, `Etiquette`), watch out for strikes, click **End GD & Crown Winner**, and climb the **City / Global Townhall** leaderboard.
6. **Optional Fluent Voice Twin (Profile):** Open **Profile → My Fluent Voice Twin**, read the 10-second sample aloud, tap **Record 10s Voice Sample**, and toggle it ON so AI Coach guidance speaks in your cloned voice (falling back cleanly to `bulbul:v4-flash` if unavailable).

## Architecture & Project Structure

- `backend/main.go` — Go REST API (`/api/health`, `/api/usage`, `/api/turn`, `/api/voice-turn`, `/api/stt`, `/api/tts`, `/api/tts/stream`, `/api/translate`, `/api/doc-parse`), Coach word-by-word rehearsal, and Token Factory orchestration
- `backend/gd_judge.go` — AI Group Discussion Judge (`POST /api/gd-turn`, `POST /api/gd-verdict`) running parallel fast-token + `sarvam-prism` host flag-word strike/auto-kick checks, `sarvam-105b-conversations` turn scoring (`substance`, `fluency`, `etiquette`), and rotating multi-gender AI roommate replies with `bulbul:v4-flash` audio
- `backend/playground.go` — Zero-config Go City Playground store (`/api/playground/presence`, `/api/playground/bubbles`, `/api/playground/bubbles/turns`, `/api/playground/leaderboard`) with live AI starter bubbles per city, peak-hour presence tracking, Townhall rankings, and optional Upstash Redis REST persistence
- `backend/research.go` — Concurrent Wikipedia + Google News RSS grounding, 3-speaker Debate panels, starter MCQs, and visual analogy flows (`POST /api/topic-brief`)
- `backend/voice_clone.go` & `frontend/src/utils/wavRecorder.js` — Browser 16kHz PCM WAV capture + `/api/voice-clone` integration with Sarvam Instant Voice Cloning
- `backend/realtime_ws.go` — Full-duplex WebSocket voice bridge (`/api/ws`) streaming mic PCM to Saaras v4 and streaming Bulbul MP3 chunks back
- `backend/budget.go` — Per-user ₹20.00 (`USER_BUDGET_PAISE`) daily signed-cookie & IP usage guard (~5 min across all modules)
- `frontend/src/components/OnboardingFlow.jsx` & `SkillHub.jsx` — 3-step onboarding with City selector, Bento Hub with XP rank progress bar, Profile editor, optional email rank linking, and Voice Twin setup
- `frontend/src/components/CityPlayground.jsx`, `GDBubbleRoom.jsx` & `utils/playgroundClient.js` — City Playground presence bar, Glowing GD Bubbles modal/cards, live AI roommate + flag-word strike/auto-kick room, AI Judge scoreboard, and City/Global Townhall Hall of Fame
- `frontend/src/components/TopicPickerModal.jsx` — Voice/text custom topic launcher with live grounding fetch
- `frontend/src/components/ConversationScene.jsx`, `SceneStageVisual.jsx` & `utils/ambience.js` — Live stage, interactive concept board, clickable MCQs, Confidence Hearts, Flow Combos, 50/50 Debate Tug-of-War, timer, Coach rehearsal loop, Web Audio SFX & ambience, and 1–3★ Report Card

## Local Setup & Installation Guide

### Prerequisites
- **Go 1.24+** ([go.dev/dl](https://go.dev/dl/))
- **Node.js 20+** and `npm` ([nodejs.org](https://nodejs.org/))
- A **Sarvam AI API key** from [indus.sarvam.ai](https://indus.sarvam.ai/key-management) *(optional for offline fallback mode; required for live Sarvam STT/TTS/LLM/Cloning)*

### 1. Clone the Repository
```bash
git clone https://github.com/yuvraj707sharma/Vartalaap.git
cd Vartalaap
```

### 2. Configure Backend Environment (`backend/.env`)
Copy `backend/.env.example` to `backend/.env`:

- **macOS / Linux:**
  ```bash
  cp backend/.env.example backend/.env
  ```
- **Windows (PowerShell):**
  ```powershell
  Copy-Item backend\.env.example backend\.env
  ```

Edit `backend/.env` and set your Sarvam API key:
```env
SARVAM_API_KEY=sk_your_sarvam_key_here
PORT=8080
```

| Optional Backend Env Var | Default | Purpose |
| --- | --- | --- |
| `USER_BUDGET_PAISE` | `2000` (₹20.00) | Per-user daily Sarvam API spend cap in paise |
| `GLOBAL_BUDGET_PAISE` | `90000` (₹900.00) | Global safety pool across all demo users |
| `BUDGET_WINDOW_HOURS` | `24` | Rolling reset window for per-user budget |
| `QUOTA_SECRET` | Derived from `SARVAM_API_KEY` | HMAC secret signing the `v_quota` browser cookie |
| `UPSTASH_REDIS_REST_URL` / `UPSTASH_REDIS_REST_TOKEN` | Empty (in-memory store) | Optional Upstash Redis persistence for City Playground presence |

*(Note: If `SARVAM_API_KEY` is left empty, the backend boots in local demo fallback mode using canned responses and browser SpeechSynthesis.)*

### 3. Run the Go Backend (`:8080`)
```bash
cd backend
go run .
```
Verify the server is healthy by opening `http://localhost:8080/api/health` (`{"sarvamConfigured":true,"status":"ok","userBudgetInr":20}`).

### 4. Install & Run the React/Vite Frontend (`:5173`)
Open a second terminal:
```bash
cd frontend
npm install
npm run dev
```

Open **http://localhost:5173** in Chrome, Edge, or Safari and allow **Microphone permission** when holding **Hold to Speak**.
Vite automatically proxies `/api/*` (including `/api/ws` WebSocket audio streaming) to `http://localhost:8080`.

*(Optional split-origin hosting: set `VITE_API_BASE` and `VITE_WS_BASE` in `frontend/.env` to point to an external Go/ARMv7 backend URL.)*

### 5. Run Tests & Production Build
```bash
cd backend && go test -count=1 -v ./...
cd ../frontend && npm run build
```

### Troubleshooting
- **Mic unavailable / HTTP blocked:** Browsers allow microphone access on `http://localhost` and `https://` URLs. When testing over LAN on a phone, deploy behind HTTPS (such as Vercel or a Cloudflare Tunnel).
- **Reset local onboarding / saved state:** Open DevTools Console and run `localStorage.clear()` then reload, or use **Profile → Re-run 3-Step Welcome**.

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
