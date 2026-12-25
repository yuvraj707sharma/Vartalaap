# Vartalaap

Vartalaap is a 3D real-world English speaking simulator built for Indian learners who understand English well enough to read and listen, yet freeze up when it is time to speak in an actual conversation.

Instead of flashcards or isolated grammar quizzes, you drop into a stylized 3D city map, enter everyday places, and talk through real tasks out loud with AI characters. Whenever you hesitate, stutter, or slip back into Hinglish, a separate Hindi mentor steps in to calm you down, break the sentence down word by word, and help you say it cleanly.

Built for the **Sarvam Year-End Hackathon** under **Resolution 04: Learn a New Skill**.

## Starting Scope (Jaipur MVP)

Rather than spreading thin across dozens of cities and menus right away, the first build focuses on a single starting neighborhood in **Jaipur** (around MI Road) so the map, voice latency, and coaching loop feel tight and responsive before we expand outward:

- **3D City Map:** Stylized 3D view of Jaipur using MapLibre GL JS and Three.js, with localized pins and street-level camera transitions.
- **Location 1 — Café:** Walk up to the counter and complete a spoken task with the barista (for example, ordering a cold coffee with less sugar and asking for the Wi-Fi password).
- **Location 2 — Taxi Stand:** Negotiate a ride, confirm your destination, and ask about the fare and pickup point in natural spoken English.

More locations (office, airport, metro) and additional Indian cities will be layered in step by step once the Jaipur loop is solid.

## How the Dual-Track Coaching Works

1. **Enter a location** from the 3D Jaipur map to load the scene and mission prompt.
2. **Hold Spacebar (or tap the Mic button)** to speak to the character in front of you.
3. **If your reply is clear and on-track:** The café barista or taxi driver responds naturally in Indian English and moves the conversation forward.
4. **If you freeze, stutter, or switch to Hinglish:** The scene softly pauses, a Hindi Coach overlay appears, and a warm mentor voice reassures you in Hindi (*"Sunn, yaha tu thoda atak gaya—ghabra mat! Isko English me aise bolenge..."*) with a word-by-word breakdown so you can repeat the line with confidence.

## Tech Stack

- **Frontend:** MapLibre GL JS v6 + Three.js for the 3D map and interactive location scenes, plus browser audio capture (`MediaRecorder` and Web Audio API).
- **Backend:** Go for low-latency conversation orchestration, session state, and streaming between the browser and Sarvam APIs.
- **Sarvam AI Stack:**
  - **Saaras v4** — Speech-to-text with native support for Indian accents and Hindi/English code-mixing.
  - **Sarvam Prism** — Fast single-pass decision scoring (`/v2/systemone`) to detect hesitation, Hinglish switches, and task progress with calibrated probabilities.
  - **Sarvam 105B** — Dual-mode generation for realistic NPC replies (`sarvam-105b-conversations`) and supportive Hindi Coach explanations.
  - **Bulbul v4 Flash** — Low-latency dual-voice text-to-speech (`en-IN` for scene characters, `hi-IN` for the Hindi mentor).

## Planned Roadmap

- Set up the Go backend service for Sarvam STT, Prism decision routing, 105B dialogue, and Bulbul TTS.
- Build the Jaipur MI Road 3D map view with interactive Café and Taxi Stand pins.
- Implement the 3D Café and Taxi Stand conversation scenes with mission tracking and the Hindi Coach overlay.
- Expand to additional Jaipur neighborhoods and new Indian cities.
