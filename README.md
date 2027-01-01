<div align="center">
  <img src="frontend/public/logo.svg" alt="Vartalaap Logo" width="88" />
  <h1>Vartalaap</h1>
  <p><strong>A voice-first multilingual skill gym across Indian cities with mid-freeze mother-tongue rescue, real-time web-grounded debates, and AI-judged City Townhall GD bubbles with live flag-word moderation.</strong></p>
  <p>
    <a href="https://vartalaap-tau.vercel.app"><strong>Live Demo (vartalaap-tau.vercel.app)</strong></a>
    &nbsp;·&nbsp;
    <a href="https://github.com/yuvraj707sharma/Vartalaap/raw/main/releases/vartalaap-android.apk"><strong>Download Android APK</strong></a>
    &nbsp;·&nbsp;
    <a href="#how-to-use-it">How to Use</a>
    &nbsp;·&nbsp;
    <a href="#single-call-voice--realtime-streaming-pipeline">Architecture</a>
    &nbsp;·&nbsp;
    <a href="#quick-start--beginner-setup-guide">Setup Guide</a>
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

- **Live Web App:** https://vartalaap-tau.vercel.app
- **Download Android APK:** [releases/vartalaap-android.apk](https://github.com/yuvraj707sharma/Vartalaap/raw/main/releases/vartalaap-android.apk) *(Source in [`android/`](android))*
- **Source Code:** https://github.com/yuvraj707sharma/Vartalaap

---

## Vartalaap Android App (Voice-First Mobile Companion)

Want a pure **ChatGPT-Voice-style hands-free mobile experience** with no text clutter? Install **[vartalaap-android.apk](https://github.com/yuvraj707sharma/Vartalaap/raw/main/releases/vartalaap-android.apk)** (`1.45 MB`, Android 8.0+):

- **BYO Keys, Zero Server Needed:** Enter your **Name**, **Mother Tongue** (11 languages), optional **Resume (`PDF`/`TXT`)**, and choose **Sarvam AI** (`sarvam-105b-conversations`) or **Google Gemini** for answers — all voice listening (`saaras:v4`) and soft female replies (`bulbul:v4-flash`) run through your **Sarvam API key**.
- **Matte-Black 3D Water-Wave Sphere UI:** Minimal pure-voice stage with a reactive blue-and-white water-wave globe and a single **tap-once hands-free** mic button (plus Do Not Disturb + background microphone Foreground Service support).
- **Duolingo-Style Progression + Mock Interviews:** Automatically greets you by name in your native language, teaches new languages step-by-step from true basics (or calibrates if you already know some) before moving to scenarios, and conducts resume-grounded mock interviews when a resume is uploaded.

---

## How to Use It

1. **Quick 3-Step Onboarding:** Enter your **Name**, select your **City**, choose your **Mother Tongue**, and pick the **Target Language** you want to speak fluently. You can switch languages, city, or name anytime in **Profile**.
2. **Pick a Practice Mode from the Home Hub:**
   - **Everyday Situations (City-Adaptive 3D Map):** Renders your selected city's custom isometric WebP map (**Jaipur**, **Bengaluru**, **Chennai**, **Pune**, **Kolkata**, **Ahmedabad**, **Lucknow**, plus a **Common City Map** for Mumbai, Delhi NCR, Hyderabad, and custom cities) with **Chai & Café**, **IT Office**, and **City Park** scenes, **Hold to Speak** / `Spacebar` / **Hands-Free** voice turns, and crisp 2-sentence replies with mid-conversation twists.
   - **Word of the Day & Pronunciation Drill (Home Hub):** Learn one practical daily word in your target language with a one-line explanation in your mother tongue, hear **Bulbul v4-flash** native audio, speak it aloud for **Saaras v4** sound-by-sound clarity pills (`clear` vs `retry`) + mother-tongue tips, and save it for review.
   - **Guided Language Path (`Basic → Advanced`):** Start from zero without textbook theory across 4 real-life speaking levels (**Level 1 · Basic** survival to **Level 4 · Advanced** fluent negotiation), progressing from **full phrase → keywords → situation only** with Coach **Meera**.
   - **Public Speaking Stage:** Type or speak any topic to step onto a stage with live Wikipedia/News facts, toggleable auditorium crowd ambience, and pointed audience Q&A.
   - **Live Debate Arena:** Enter any motion; a multi-gender AI panel (*Ananya · Moderator*, *Rohan · Pro-Motion*, *Meera · Counter-Debater*) opens the floor while **Confidence / Stance** signals shift the live **50/50 Crowd Tug-of-War (`You vs. Panel`)** meter.
   - **Learn Any New Skill (Desi ELI5 Buddy):** Enter any concept (like *How APIs work* or *How UPI works*) and learn it in your mother tongue via everyday Indian analogies (*Aloo ke Parathe*, *Chole Bhature*, *Chai Tapri*, *Gully Cricket*), **3-Step Visual Concept Boards**, and concrete twist challenges that ask you to explain concepts back in your own words.
   - **City Playground & Townhall:** Switch cities to explore live **Glowing GD Bubbles**, create rooms with custom host **Flag Words** and `1` or `2` strike kick rules, earn **AI GD Judge** turn scores (`Substance`, `Fluency`, `Etiquette`), and climb the **City / Global Townhall** leaderboard.
3. **Live Speech Streaming & Adaptive Coach Ladder:**
   - **Realtime Streaming (Go WebSocket / `VITE_WS_BASE`):** On local dev or when `VITE_WS_BASE` points at the Go server, your mic streams live audio directly to **Saaras v4** in the language you are actually speaking, showing live `"Hearing: …"` captions and automatically kicking off the AI reply on mic release, hands-free pause, or after ~**48 spoken words** — then streams audio back.
   - **Vercel Serverless Mode:** Since serverless functions cannot hold persistent WebSockets, the hosted Vercel deployment shows live browser word previews while you speak and sends accurate `saaras:v4` audio/text cleanly right after you finish.
   - **Scaffold → Fade → Solo + Gentle Ramble Upgrade:** **1st freeze** gives the full phrase in your mother tongue + target language; **2nd freeze** fades to 2–3 starter keywords; **3rd time** puts you solo. If you ramble or stack fillers (*"matlab"*, *"basically"*, *"you know"*), the Coach steps in once with one shorter cleaner line **without costing a Confidence Heart** — and any genuine earlier slip is recalled naturally every 3rd turn.
4. **Report Card, Confidence Hearts & Saved Phrases:** Keep your **3 Confidence Hearts** and build **Flow Combos**, click **Finish & Grade** anytime for a **1–3★ Mastery Report Card** (`Before → After`, consistency verdict, and a real-life mini task), and review rescued phrases inside **Saved Phrases**.
5. **Optional Fluent Voice Twin (Profile):** Record a 10-second voice sample in **Profile → My Fluent Voice Twin** to hear Coach guidance spoken in your own cloned voice via Sarvam Instant Voice Cloning (with `bulbul:v4-flash` always ready as fallback).

---

## Sarvam AI Products Used

Vartalaap integrates **7 Sarvam AI products and Token Factory models**:

| Sarvam Product / Model | Endpoint Used | Role in Vartalaap |
| --- | --- | --- |
| **Token Factory · `sarvam-105b-conversations`** | `POST /v2/chat/completions` | Runs single-call scene replies (<= 2 short sentences), 3-speaker Debate panels, Guided Language Path steps, Desi ELI5 twist challenges, concise Ramble Upgrades, word-by-word Coach evaluation, AI GD Judge scoring, and Report Cards |
| **Token Factory · `sarvam-prism`** | `POST /v2/systemone` (`noul` + `choice`) | Moderates live City Playground GD bubbles (host Flag-Word rules, off-topic/toxicity checks, and argument quality scoring) |
| **Saaras (`saaras:v4`)** | `POST /speech-to-text` & `wss://api.sarvam.ai/speech-to-text-realtime/ws` (`codemix`) | Transcribes target speech and regional code-mixed speech accurately, even mid-sentence switches |
| **Bulbul (`bulbul:v4-flash`)** | `POST /text-to-speech/stream` & `wss://api.sarvam.ai/text-to-speech/ws` (`mp3`) | Speaks with persona- and gender-matched regional voices across all 11 supported languages |
| **Instant Voice Cloning** | `/voices/create` & `/voices/clone/stream` | Powers the optional **My Fluent Voice Twin** feature inside Profile settings |
| **Mayura (`mayura:v1`)** | `POST /translate` (`modern-colloquial`) | Translates saved phrases across Indian languages inside **Saved Phrases** |
| **Document AI (`sarvam-vision-v1`)** | `POST /doc-ai/v1/job/parse` | Parses uploaded PDFs or study notes images into a live Feynman Teach Mode session |

### Supported Languages (Any-to-Any Native ↔ Target)
`English (en-IN)`, `Hindi (hi-IN)`, `Bengali (bn-IN)`, `Tamil (ta-IN)`, `Telugu (te-IN)`, `Marathi (mr-IN)`, `Gujarati (gu-IN)`, `Kannada (kn-IN)`, `Malayalam (ml-IN)`, `Punjabi (pa-IN)`, and `Odia (od-IN / or-IN)` — every language has distinct Coach, Male NPC, and Female NPC Bulbul voices.

---

## Single-Call Voice & Realtime Streaming Pipeline

Vartalaap keeps turns fast in two ways:
1. **Live WS Streaming (Local / `VITE_WS_BASE`):** Streams mic audio straight to `saaras:v4` in the language you are actually speaking, prints live `"Hearing: …"` captions, and auto-triggers on release, hands-free silence, or ~48 words — then streams Bulbul MP3 audio back. *(Hosted Vercel deployments use quiet HTTPS uploads cleanly after you finish speaking.)*
2. **One Model Call Per Normal Turn:** Instant deterministic checks handle freezes, native-script switches, filler/ramble detection, and every-3rd-turn weakness recall locally, so normal conversation turns run in a **single Sarvam 105B call** without blocking behind an extra pre-flight LLM check (while **Sarvam Prism** moderates and grades City Playground GD bubbles).

```mermaid
flowchart LR
    U["Browser Mic / Text Fallback"] -->|"Realtime WS (Local/VITE_WS_BASE) or HTTPS (Vercel)"| B["Go Server + ₹20/day Budget Guard"]
    B -->|"codemix STT in active language"| STT["Sarvam Saaras v4"]
    STT -->|"Instant Local Gate"| G{"Freeze / Filler Ramble / Solo?"}
    G -->|"Freeze 1→2→3 or Ramble"| C["Ladder Coach or Heart-Safe Upgrade"]
    G -->|"Normal Turn (+ 3rd-Turn Recall)"| LLM["Single Sarvam 105B Call (<= 2 Sentences)"]
    C --> TTS["Bulbul v4-flash / Voice Twin MP3"]
    LLM --> TTS
    B -.->|"GD Bubble Guard"| PRISM["Sarvam Prism (Flag Words + GD Quality)"]
    TTS -->|"Streamed or Inline Audio + HUD"| U
```

## How Everything Is Wired (Simple Guide)

Think of Vartalaap as **three simple layers talking to each other**:

```text
[ Your Phone / Browser (React + Vite UI) ]
   │  1. Streams mic audio live via WS (/api/ws when VITE_WS_BASE or localhost is used)
   │     or sends audio/quiet-mode text after finish on Vercel HTTPS (/api/turn, /api/voice-turn, /api/gd-turn)
   ▼
[ Go Server (backend/main.go + realtime_ws.go) ]
   │  2. Checks per-user ₹20/day budget guard (budget.go) so no one drains credits
   │  3. Runs a fast, single-turn voice loop:
   │       • Transcribes in your active speaking language via Saaras v4 (codemix)
   │       • Instant local checks catch freezes (full phrase → keywords → solo), filler rambles, and 3rd-turn slips
   │       • Makes ONE Sarvam 105B call (grounded with Wikipedia + Google News) for <= 2 sentence replies
   │       • Runs Sarvam Prism in parallel inside City Playground GD Bubbles for Flag-Word & quality scoring
   │       • Synthesizes Bulbul v4-flash (or Voice Twin, silent fallback to Bulbul) -> MP3 audio
   │  4. Evaluates pronunciation via monotonic Indic/Latin syllable matching & syncs Playground rooms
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

## Quick Start & Beginner Setup Guide

### Option A: Try Instantly (No Setup Required)
Open **[https://vartalaap-tau.vercel.app](https://vartalaap-tau.vercel.app)** on your phone or laptop:
- **No sign-up or login wall** — enter your name, city, mother tongue, and target language to start right away.
- **No microphone? No problem** — every speaking screen, Word of the Day drill, and City Playground room includes a quiet-mode text box so anyone can test everything silently.

---

### Option B: Run on Your Own Computer (Beginner Step-by-Step)

You only need **two free terminal windows** running side by side — one for the **Go backend** (brain) and one for the **React frontend** (screen).

#### Step 1 — Install the Required Tools (One-Time)
Download and install these three free tools using their default installers:
1. **Git** — [git-scm.com/downloads](https://git-scm.com/downloads)
2. **Go (1.24 or newer)** — [go.dev/dl](https://go.dev/dl/)
3. **Node.js (20 or newer, includes `npm`)** — [nodejs.org](https://nodejs.org/)

Open a new terminal (**PowerShell** on Windows, or **Terminal** on Mac/Linux) and make sure all three print a version number:
```bash
git --version
go version
node -v
```
*(If any command says "not found", close and reopen your terminal after installing.)*

#### Step 2 — Download Vartalaap
Run these two lines to download the project and step inside its folder:
```bash
git clone https://github.com/yuvraj707sharma/Vartalaap.git
cd Vartalaap
```

#### Step 3 — Add Your Sarvam API Key *(Optional)*
- **Want zero-config local demo mode?** Skip straight to **Step 4** — Vartalaap still boots and lets you click/speak through local fallback scenes without any API key.
- **Want live Sarvam AI voices, speech recognition & grading?** Grab a free API key from [indus.sarvam.ai](https://indus.sarvam.ai/key-management), create your `.env` file, and paste your key:

  - **Windows (PowerShell):**
    ```powershell
    Copy-Item backend\.env.example backend\.env
    notepad backend\.env
    ```
  - **macOS / Linux:**
    ```bash
    cp backend/.env.example backend/.env
    nano backend/.env
    ```

  Inside `backend/.env`, replace the placeholder with your real key and save:
  ```env
  SARVAM_API_KEY=sk_your_sarvam_key_here
  PORT=8080
  ```

<details>
<summary>Optional environment variables (budget cap & Redis persistence)</summary>

| Variable | Default | What it controls |
| --- | --- | --- |
| `USER_BUDGET_PAISE` | `2000` (`₹20.00`) | Daily Sarvam AI spend cap per visitor in paise |
| `GLOBAL_BUDGET_PAISE` | `90000` (`₹900.00`) | Global credit safety pool across all demo traffic |
| `BUDGET_WINDOW_HOURS` | `24` | Budget reset window in hours |
| `QUOTA_SECRET` | Derived from API key | HMAC secret for signing the `v_quota` browser cookie |
| `UPSTASH_REDIS_REST_URL` / `UPSTASH_REDIS_REST_TOKEN` | Empty (in-memory) | Optional Redis persistence for City Playground presence & leaderboards |

</details>

#### Step 4 — Start the App (Open 2 Terminal Windows)

**Terminal 1 — Start the Backend (keep this window open!):**
```bash
cd Vartalaap/backend
go run .
```
Wait a few seconds until you see:
> `Vartalaap Go server listening on :8080`
> *(You can also double-check by opening [http://localhost:8080/api/health](http://localhost:8080/api/health) in your browser — it should show `"status":"ok"`.)*

**Terminal 2 — Start the Frontend (open a brand-new terminal window):**
```bash
cd Vartalaap/frontend
npm install
npm run dev
```
*(Wait about 20–30 seconds the first time while `npm install` downloads packages.)* When ready, you will see:
> `Local: http://localhost:5173/`

#### Step 5 — Open & Start Speaking!
1. Open **[http://localhost:5173](http://localhost:5173)** in **Chrome**, **Edge**, or **Safari**.
2. Complete the 30-second onboarding (**Name → City → Mother Tongue → Target Language**).
3. When the browser asks for **Microphone permission**, click **Allow** — then **Hold to Speak** (or hold **Spacebar** on a laptop, or toggle **Hands-Free**).
   - *Testing quietly without a mic?* Click **"Type instead (No mic / Quiet mode)"** inside any scene or **"Type to Test"** inside Word of the Day.

#### Quick Troubleshooting for Beginners
- **"Failed to fetch" or AI isn't replying locally:** Check that **Terminal 1 (`go run .`)** is still open and didn't close with an error.
- **Browser blocked my microphone:** Click the lock/tune icon next to `localhost:5173` in your address bar → set **Microphone** to **Allow** → reload the page.
- **Port `8080` or `5173` already in use:** Stop the older terminal window with `Ctrl + C`, or set `PORT=8081` in `backend/.env`.

---

### Option C: Production Hosting (Linux / VPS, Mobile Server & Vercel)

#### 1. Self-Hosting on macOS, Linux, or a Cloud VPS
Build one zero-dependency Go binary + static React bundle:
```bash
# 1. Build backend binary
cd backend
go test -count=1 ./...
go build -o vartalaap-server .
./vartalaap-server

# 2. Build frontend static files
cd ../frontend
npm install
npm run build
```
Put `./vartalaap-server` behind **Nginx**, **Caddy**, or **Cloudflare Tunnel** over HTTPS so mobile microphones work outside `localhost`. If the frontend and backend sit on different domains, add `frontend/.env` before `npm run build`:
```env
VITE_API_BASE=https://your-backend-domain.com
VITE_WS_BASE=wss://your-backend-domain.com
```

#### 2. Personal Mobile Phone Server (Moto C Plus Edge Hosting)
Alongside Vercel (`vercel.json`), I run the Go backend directly on my own **Moto C Plus mobile phone** as a lightweight Linux/ARMv7 edge server — showing how nimble a single static Go binary + WebP frontend is compared to cold-starting free-tier dynos:
```bash
cd backend
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/vartalaap-arm7 .
```
Copy `dist/vartalaap-arm7` and `backend/.env` to the device, run `chmod +x vartalaap-arm7 && ./vartalaap-arm7`, and expose port `8080` over HTTPS (e.g., Cloudflare Tunnel).

#### 3. Vercel Single-Origin Deployment
[`vercel.json`](vercel.json) maps `/api/(.*)` to `backend/main.go` and `/(.*)` to `frontend`:
```bash
vercel env add SARVAM_API_KEY production
vercel --prod
```

---

## Future Scope

- **Native Mobile App:** Package Vartalaap as a dedicated **mobile app** (Android first, with smooth background audio, haptic feedback, and offline Saved Phrases review).
- **Deeper Gamification Loop:** Expand Vartalaap's core game mechanics (3 Confidence Hearts, Flow Combos, Rank Tiers, 1–3★ Mastery, Debate Tug-of-War, and City Playground points) with daily speaking streaks, city challenges, unlockable practice badges, and richer real-time competitive rounds.
- **Persistent Cross-Device Sync:** Connect real-time multi-device WebSockets and persistent cloud database storage for global City Playground rooms and verified Townhall leaderboards.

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
