<div align="center">
  <img src="frontend/public/logo.svg" alt="Vartalaap Logo" width="88" />
  <h1>Vartalaap</h1>
  <p><strong>A voice-first multilingual skill gym across Indian cities with mid-freeze mother-tongue rescue, real-time web-grounded debates, and AI-judged City Townhall GD bubbles with live flag-word moderation.</strong></p>
  <p>
    <a href="https://vartalaap-tau.vercel.app"><strong>Live Demo (vartalaap-tau.vercel.app)</strong></a>
    &nbsp;·&nbsp;
    <a href="#how-to-use-it">How to Use</a>
    &nbsp;·&nbsp;
    <a href="#parallel-voice--ai-pipeline">Architecture</a>
    &nbsp;·&nbsp;
    <a href="#step-by-step-setup-guide">Setup Guide</a>
  </p>
  <p>
    <em>Built under the <strong>Sarvam Year-End Hackathon</strong> · Track: <strong>Resolution 04 — Learn a New Skill</strong></em>
  </p>
</div>

---

## Screenshots at a Glance

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/01-bento-hub.png" alt="Bento Skill Hub with Word of the Day and Basic-to-Advanced Language Path" /><br />
      <strong>Bento Skill Hub, Word of the Day &amp; Basic → Advanced Path</strong>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/02-city-map.png" alt="Clean Isometric City Map with Playable Rooms" /><br />
      <strong>City-Adaptive Isometric Map (Zero Clutter Hotspots)</strong>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/03-coach-rescue.png" alt="Native Mother-Tongue Coach Rescue and Word-by-Word Rehearsal" /><br />
      <strong>Live Scene + Word-by-Word Native Coach Rescue</strong>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/04-playground-townhall.png" alt="City Playground Glowing GD Bubbles and Townhall Leaderboard" /><br />
      <strong>City Playground, Flag-Word Guard &amp; Townhall Leaderboard</strong>
    </td>
  </tr>
</table>

---

## What is Vartalaap?

Millions of Indian students and job seekers understand English or a second language clearly in their head, yet freeze or fall back into their mother tongue the second a real interview, café order, or heated debate throws an unexpected follow-up question.

**Vartalaap** is a voice-first, multilingual real-world skill gym built with **Go**, **React**, and **Sarvam AI**. Pick your **Mother Tongue** and **Target Speaking Language** across 11 Indian languages + English, step into interactive 3D situations or live debate/public speaking stages, get **word-by-word spoken rescue coaching** whenever you get stuck, and join **City Playground** rooms with AI Judge scoring.

- **Live App:** https://vartalaap-tau.vercel.app
- **Source Code:** https://github.com/yuvraj707sharma/Vartalaap

---

## How to Use It

1. **Quick 3-Step Onboarding:** Enter your **Name**, select your **City**, choose your **Mother Tongue**, and pick the **Target Language** you want to speak fluently. You can switch languages, city, or name anytime in **Profile**.
2. **Pick a Practice Mode from the Home Hub:**
   - **Everyday Situations (City-Adaptive 3D Map):** Renders your selected city's custom isometric WebP map (**Jaipur**, **Bengaluru**, **Chennai**, **Pune**, **Kolkata**, **Ahmedabad**, **Lucknow**, plus a **Common City Map** for Mumbai, Delhi NCR, Hyderabad, and custom cities) with **Chai & Café**, **IT Office**, and **City Park** scenes, **Hold to Speak** / `Spacebar` / **Hands-Free** voice turns, and realistic mid-conversation surprises.
   - **Word of the Day & Pronunciation Drill (Home Hub):** Learn one practical daily word in your target language with a one-line explanation in your mother tongue, hear **Bulbul v4-flash** native audio, speak it aloud for **Saaras v4** sound-by-sound clarity pills (`clear` vs `retry`) + mother-tongue tips, and save it for review.
   - **Guided Language Path (`Basic → Advanced`):** Start from zero without textbook theory across 4 real-life speaking levels (**Level 1 · Basic** survival to **Level 4 · Advanced** fluent negotiation) with bilingual coaching by **Meera**.
   - **Public Speaking Stage:** Type or speak any topic to step onto a stage with live Wikipedia/News facts, toggleable auditorium crowd ambience, and pointed audience Q&A.
   - **Live Debate Arena:** Enter any motion; a multi-gender AI panel (*Ananya · Moderator*, *Rohan · Pro-Motion*, *Meera · Counter-Debater*) opens the floor while **Sarvam Prism** shifts a live **50/50 Crowd Tug-of-War (`You vs. Panel`)** meter.
   - **Learn Any New Skill (Desi ELI5 Buddy):** Enter any concept (like *How UPI works*) and learn it in your mother tongue via everyday Indian analogies (*Aloo ke Parathe*, *Chai Tapri*, *Gully Cricket*), clickable **3-Step Visual Concept Boards**, and interactive **MCQ Checkpoints**.
   - **City Playground & Townhall:** Switch cities to explore live **Glowing GD Bubbles**, create rooms with custom host **Flag Words** and `1` or `2` strike kick rules, earn **AI GD Judge** turn scores (`Substance`, `Fluency`, `Etiquette`), and climb the **City / Global Townhall** leaderboard.
3. **Word-by-Word AI Coach Rescue:** Whenever you freeze, tap **Hint → Coach**, or speak in your mother tongue, your AI Coach explains what was just asked and walks you through the reply word-by-word before handing the mic back to you solo.
4. **Report Card, Confidence Hearts & Saved Phrases:** Keep your **3 Confidence Hearts** and build **Flow Combos**, click **Finish & Grade** anytime for a **1–3★ Mastery Report Card** (`Before → After`, consistency verdict, and a real-life mini task), and review rescued phrases inside **Saved Phrases**.
5. **Optional Fluent Voice Twin (Profile):** Record a 10-second voice sample in **Profile → My Fluent Voice Twin** to hear Coach guidance spoken in your own cloned voice via Sarvam Instant Voice Cloning (with `bulbul:v4-flash` always ready as fallback).

---

## Sarvam AI Products Used

Vartalaap integrates **7 Sarvam AI products and Token Factory models**:

| Sarvam Product / Model | Endpoint Used | Role in Vartalaap |
| --- | --- | --- |
| **Token Factory · `sarvam-105b-conversations`** | `POST /v2/chat/completions` | Drives multi-turn roleplay, 3-speaker Debate panels, Desi ELI5 teaching & MCQs, word-by-word Coach evaluation, AI GD Judge scoring, and Report Cards |
| **Token Factory · `sarvam-prism`** | `POST /v2/systemone` (`noul` + `choice`) | Evaluates fluency breakdown, debate contradictions, composure score, and host flag-word / toxicity moderation in parallel |
| **Saaras (`saaras:v4`)** | `POST /speech-to-text` & `wss://api.sarvam.ai/speech-to-text-realtime/ws` (`codemix`) | Transcribes target speech and regional code-mixed speech accurately, even mid-sentence switches |
| **Bulbul (`bulbul:v4-flash`)** | `POST /text-to-speech/stream` & `wss://api.sarvam.ai/text-to-speech/ws` (`mp3`) | Speaks with persona- and gender-matched regional voices across all 11 supported languages |
| **Instant Voice Cloning** | `/voices/create` & `/voices/clone/stream` | Powers the optional **My Fluent Voice Twin** feature inside Profile settings |
| **Mayura (`mayura:v1`)** | `POST /translate` (`modern-colloquial`) | Translates saved phrases across Indian languages inside **Saved Phrases** |
| **Document AI (`sarvam-vision-v1`)** | `POST /doc-ai/v1/job/parse` | Parses uploaded PDFs or study notes images into a live Feynman Teach Mode session |

### Supported Languages (Any-to-Any Native ↔ Target)
`English (en-IN)`, `Hindi (hi-IN)`, `Bengali (bn-IN)`, `Tamil (ta-IN)`, `Telugu (te-IN)`, `Marathi (mr-IN)`, `Gujarati (gu-IN)`, `Kannada (kn-IN)`, `Malayalam (ml-IN)`, `Punjabi (pa-IN)`, and `Odia (od-IN / or-IN)` — every language has distinct Coach, Male NPC, and Female NPC Bulbul voices.

---

## Parallel Voice & AI Pipeline

Before diving into code, here is how one spoken turn stays low-latency: after `saaras:v4` transcribes your voice first, Vartalaap runs **Sarvam Prism** (confidence, hesitation, stance, or GD flag-word checks) **in parallel** with **Sarvam 105B** response generation and Wikipedia/News grounding before streaming back **Bulbul v4-flash** (or your Voice Twin) audio.

```mermaid
flowchart LR
    U["Browser Mic / Text Fallback"] -->|Audio or Text| B["Go Server + ₹20/day Budget Guard"]
    B -->|codemix STT| STT["Sarvam Saaras v4"]
    STT -->|Hesitation / Script Check| G{"Stuck or Native Script?"}
    G -->|Yes| C["Hint / Word-by-Word Native Coach"]
    G -->|No| P["Parallel Fan-Out"]
    P --> PRISM["Sarvam Prism: Composure, Stance & Flag Words"]
    P --> CTX["Wikipedia + Google News RSS Grounding"]
    P --> LLM["Sarvam 105B Conversations: NPC / Debate / GD Judge"]
    PRISM --> M["Merge Score, Hearts & Response"]
    CTX --> M
    LLM --> M
    C --> TTS["Bulbul v4-flash / Voice Twin MP3"]
    M --> TTS
    TTS -->|Audio + HUD Update| U
```

## How Everything Is Wired (Simple Guide)

Think of Vartalaap as **three simple layers talking to each other**:

```text
[ Your Phone / Browser (React + Vite UI) ]
   │  1. Captures your mic audio (or quiet-mode text input if no mic is available)
   │     via HTTPS (/api/turn, /api/voice-turn, /api/gd-turn, /api/vocab-check) or WS (/api/ws)
   ▼
[ Go Server (backend/main.go) ]
   │  2. Checks per-user ₹20/day budget guard (budget.go) so no one drains credits
   │  3. Runs tasks in parallel for low latency:
   │       • Calls Saaras v4 first so it transcribes what you spoke (even code-mixed Indian scripts)
   │       • Calls Wikipedia + Google News RSS (research.go) for fresh real-world facts
   │       • Calls Sarvam Prism to judge fluency, composure, or host Flag Words
   │       • Calls Sarvam 105B to generate the next conversational reply, Coach tip, or Judge score
   │       • Calls Bulbul v4-flash (or your Voice Twin, falling back silently to Bulbul) -> MP3 audio
   │  4. Evaluates pronunciation via exact + Indic/Latin consonant-skeleton matching & tracks Playground state
   ▼
[ Back to Your Browser ]
   └─ Streams voice audio + updates Hearts, Tug-of-War bar, Coach card, or Report Card!
```

### Project File Map
- `frontend/src/App.jsx` & `App.css` — Navigation shell (mobile bottom bar + desktop rail), state persistence, and Warm Cream & Terracotta theme
- `frontend/src/components/OnboardingFlow.jsx` & `SkillHub.jsx` — 3-step onboarding (Name, City, Languages), Bento Skill Hub, Word of the Day pronunciation drill, Guided `Basic → Advanced` path, Rank progress bar, and Profile / Voice Twin settings
- `frontend/src/components/CityMapStage.jsx` & `ConversationScene.jsx` — City-adaptive WebP maps (Jaipur, Bengaluru, Chennai, Pune, Kolkata, Ahmedabad, Lucknow, and Common fallback), live audio streaming, Web Audio SFX/ambience, word-by-word Coach rehearsal, and Report Card
- `frontend/src/components/CityPlayground.jsx` & `GDBubbleRoom.jsx` — Glowing GD Bubbles, Host Flag-Word kick rules, live AI Judge scoreboard, and Townhall leaderboard
- `backend/main.go`, `vocab_path.go`, `research.go`, `realtime_ws.go`, `voice_clone.go`, `gd_judge.go`, `playground.go`, `budget.go` — Complete Go backend with zero heavy framework bloat

---

## Step-by-Step Setup Guide

### Prerequisites
- **Go 1.24+** ([go.dev/dl](https://go.dev/dl/))
- **Node.js 20+** and `npm` ([nodejs.org](https://nodejs.org/))
- A **Sarvam AI API key** from [indus.sarvam.ai](https://indus.sarvam.ai/key-management) *(optional — if omitted, the backend runs in local offline demo fallback mode)*

### 1. Clone & Configure Environment

```bash
git clone https://github.com/yuvraj707sharma/Vartalaap.git
cd Vartalaap
```

Create `backend/.env` from `backend/.env.example`:

- **Windows (PowerShell):**
  ```powershell
  Copy-Item backend\.env.example backend\.env
  ```
- **macOS / Linux / VPS:**
  ```bash
  cp backend/.env.example backend/.env
  ```

Open `backend/.env` and add your key:
```env
SARVAM_API_KEY=sk_your_sarvam_key_here
PORT=8080
```

| Optional Env Var | Default | Purpose |
| --- | --- | --- |
| `USER_BUDGET_PAISE` | `2000` (₹20.00) | Per-user daily Sarvam usage limit in paise |
| `GLOBAL_BUDGET_PAISE` | `90000` (₹900.00) | Global safety pool across all demo traffic |
| `BUDGET_WINDOW_HOURS` | `24` | Budget reset window in hours |
| `QUOTA_SECRET` | Derived from API key | HMAC secret for signing the `v_quota` cookie |
| `UPSTASH_REDIS_REST_URL` / `UPSTASH_REDIS_REST_TOKEN` | Empty (in-memory) | Optional Upstash Redis REST persistence for Playground presence |

---

### 2. Run on Windows

1. **Start the Go backend** in PowerShell Terminal 1:
   ```powershell
   cd backend
   go run .
   ```
   Confirm `http://localhost:8080/api/health` returns `{"sarvamConfigured":true,"status":"ok","userBudgetInr":20}`.
2. **Start the React/Vite frontend** in PowerShell Terminal 2:
   ```powershell
   cd frontend
   npm install
   npm run dev
   ```
3. Open **http://localhost:5173** in Chrome or Edge and allow Microphone permission.

---

### 3. Run on macOS / Linux / Any VPS or Cloud Machine

1. **Build and run the Go backend** (single standalone binary with zero runtime dependencies):
   ```bash
   cd backend
   go test -count=1 ./...
   go build -o vartalaap-server .
   ./vartalaap-server
   ```
   *(On a VPS, put `./vartalaap-server` behind Nginx/Caddy/Cloudflare Tunnel over HTTPS so browser microphones work on all mobile and desktop browsers.)*
2. **Build the frontend static bundle** (or run `npm run dev` locally):
   ```bash
   cd ../frontend
   npm install
   npm run build
   ```
   If hosting frontend & backend on different domains, create `frontend/.env` before `npm run build`:
   ```env
   VITE_API_BASE=https://your-backend-domain.com
   VITE_WS_BASE=wss://your-backend-domain.com
   ```

---

### 4. Personal Mobile Phone Server (Moto C Plus Edge Hosting)

In addition to the Vercel deployment (`vercel.json`), I currently deploy and run the Go backend directly on my own **Moto C Plus mobile phone** as a personal lightweight Linux/ARMv7 edge server — proving how fast and resource-friendly a zero-dependency Go binary + WebP frontend can be compared to sleeping free-tier cloud dynos.

To cross-compile the exact static ARMv7 binary for a phone or low-RAM Linux/ARM device:
```bash
cd backend
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vartalaap-arm7 .
```
Transfer `dist/vartalaap-arm7` and `backend/.env` to the device, mark executable (`chmod +x vartalaap-arm7`), start `./vartalaap-arm7`, and expose port `8080` securely via HTTPS (e.g., Cloudflare Tunnel).

---

### Vercel Single-Origin Deployment

[`vercel.json`](vercel.json) maps `/api/(.*)` to `backend/main.go` and `/(.*)` to `frontend`:
```bash
vercel env add SARVAM_API_KEY production
vercel --prod
```

---

## Future Scope

- **Native Mobile App:** Package Vartalaap as a dedicated **mobile app** (Android first, with smooth background audio, haptic feedback, and offline Saved Phrases review).
- **Deeper Gamification Loop:** Right now Vartalaap includes foundational game mechanics (3 Confidence Hearts, Flow Combos, Rank Tiers, 1–3★ Mastery, Debate Tug-of-War, and City Playground points), and we are actively expanding the **gamification** layer — daily speaking streaks, city challenges, unlockable practice badges, and richer real-time competitive rounds so practicing feels genuinely addictive.
- **Live Multi-User City Playground Sync & Voice-First Polish:** Replace seeded City Playground starter data with fully persisted multi-device database rooms/leaderboards, refine strict press-and-hold vs. Hands-Free VAD mic behavior, and make the Native Coach speak its guidance aloud immediately upon tapping **Coach**.

---

## Contribution Guide

Contributions, bug reports, voice/language improvements, and UI polish are welcome!

1. **Fork** the repository and create a feature branch:
   ```bash
   git checkout -b feat/your-improvement
   ```
2. Make focused changes and keep comments/docs clear.
3. **Run verification checks** before opening a Pull Request:
   ```bash
   cd backend && go test -count=1 -v ./...
   cd ../frontend && npm run build
   ```
4. **Open a Pull Request** describing what problem you fixed or what skill module/language improvement you added (screenshots or short screen recordings for UI/audio changes help a lot).

---

## Code of Conduct

Vartalaap is a learning space built to help people overcome stage fright and language hesitation. Everyone participating in issues, discussions, pull requests, or City Playground rooms agrees to:

- **Be respectful and encouraging:** Never mock accents, pronunciation, grammar slips, or regional languages.
- **Keep interactions constructive:** Critique ideas and code kindly with actionable suggestions.
- **Zero harassment or abuse:** Hate speech, profanity, spam, or hostile behavior is unacceptable across both repository threads and live practice rooms.
- **Respect privacy:** Never commit API keys, personal `.env` files, or private user recordings.

---

<div align="center">
  <p>Built with ❤️ and <strong>Sarvam AI</strong> under the <strong>Sarvam Year-End Hackathon</strong></p>
</div>
