import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  Award,
  Crown,
  Flame,
  Mic,
  Send,
  ShieldAlert,
  Sparkles,
  Square,
  Users,
} from 'lucide-react';
import { findLanguage } from '../scene/locations';
import {
  playCelebrationChime,
  playFluentChime,
  playMicChime,
  playStrikeBuzzer,
} from '../utils/ambience';
import {
  fetchBubbleTurns,
  getOrCreateGuestId,
  recordTownhallScore,
} from '../utils/playgroundClient';
import { playAudioBase64, playVoice, stopVoice, unlockVoiceAudio } from '../utils/voice';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

const ROOMMATE_AVATARS = [
  { name: 'Aarav', badge: 'A', role: 'Data Debater' },
  { name: 'Kavya', badge: 'K', role: 'Questioner' },
  { name: 'Kabir', badge: 'Kb', role: 'Realist' },
  { name: 'Ananya', badge: 'An', role: 'Storyteller' },
];

export default function GDBubbleRoom({ bubble, profile, onAwardPoints, onBack }) {
  const userName = profile?.name || 'You';
  const nativeSpec = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetSpec = findLanguage(bubble?.targetLang || profile?.targetLang, 'en-IN');
  const maxStrikes = Number(bubble?.maxStrikes || 2);

  const [turns, setTurns] = useState([
    {
      id: 'welcome-turn',
      speaker: bubble?.hostName || 'AI Judge',
      role: 'peer',
      text: `Welcome to "${bubble?.topic}"! Speak cleanly in ${targetSpec.name}. Watch out for banned words: ${(bubble?.flagWords || []).join(', ') || 'none'}.`,
    },
  ]);
  const [scores, setScores] = useState({ [userName]: 0 });
  const [strikes, setStrikes] = useState(0);
  const [kicked, setKicked] = useState(false);
  const [strikeAlert, setStrikeAlert] = useState(null);
  const [lastJudge, setLastJudge] = useState(null);
  const [activeSpeakerName, setActiveSpeakerName] = useState(bubble?.hostName || 'Aarav');
  const [textDraft, setTextDraft] = useState('');
  const [isRecording, setIsRecording] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [verdict, setVerdict] = useState(null);

  const mediaRecorderRef = useRef(null);
  const chunksRef = useRef([]);
  const feedEndRef = useRef(null);

  useEffect(() => {
    feedEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [turns, strikeAlert, verdict]);

  useEffect(() => () => stopVoice(), []);

  // Poll bubble turns every 3.5s while active & visible so peers stay synced without stomping live submits
  const syncTurns = useCallback(async () => {
    if (!bubble?.id || kicked || verdict || isSubmitting || document.hidden) return;
    const data = await fetchBubbleTurns(API_BASE, bubble.id);
    if (Array.isArray(data?.turns) && data.turns.length > 0) {
      setTurns((prev) => {
        const welcome = prev[0];
        if (data.turns.length < prev.length - 1) return prev;
        return [welcome, ...data.turns];
      });
    }
    if (data?.scores && Object.keys(data.scores).length > 0) {
      setScores((prev) => ({ ...prev, ...data.scores }));
    }
  }, [bubble?.id, isSubmitting, kicked, verdict]);

  useEffect(() => {
    if (kicked || verdict) return undefined;
    syncTurns();
    const timer = setInterval(syncTurns, 3500);
    return () => clearInterval(timer);
  }, [kicked, syncTurns, verdict]);

  const handleTurnResult = useCallback(
    async (data) => {
      if (data.flagged) {
        playStrikeBuzzer();
        setStrikes(data.nextStrikes || strikes + 1);
        setStrikeAlert({
          reason: data.flagReason,
          matchedWord: data.matchedWord,
          coachNote: data.coachNote,
          kicked: Boolean(data.kicked),
        });
        setTurns((prev) => [
          ...prev,
          {
            id: `strike-${Date.now()}`,
            speaker: '🛡️ Host Guard',
            role: 'system',
            flagged: true,
            text: data.coachNote || `Flagged word detected: ${data.matchedWord}`,
          },
        ]);
        if (data.kicked) {
          setKicked(true);
        }
        return;
      }

      playFluentChime();
      setStrikeAlert(null);
      const pts = Number(data.pointsAwarded || 15);
      setScores((prev) => ({ ...prev, [userName]: (prev[userName] || 0) + pts }));
      setLastJudge({
        points: pts,
        breakdown: data.breakdown,
        judgeNote: data.judgeNote,
      });
      onAwardPoints?.(pts, pts);
      recordTownhallScore(API_BASE, profile, pts, pts);

      const cleanUserEntry = {
        id: `u-${Date.now()}`,
        speaker: userName,
        role: 'user',
        text: data.transcript,
        pointsAwarded: pts,
        judgeNote: data.judgeNote,
      };
      const additions = [cleanUserEntry];

      if (data.aiPeerReply) {
        setActiveSpeakerName(data.aiPeerName || 'Kavya');
        additions.push({
          id: `p-${Date.now() + 1}`,
          speaker: data.aiPeerName || 'Kavya',
          role: 'peer',
          text: data.aiPeerReply,
        });
      }
      setTurns((prev) => [...prev, ...additions]);

      if (data.audioBase64) {
        playAudioBase64({
          base64: data.audioBase64,
          mimeType: data.audioMimeType || 'audio/mpeg',
          speaker: data.audioSpeaker || '',
          fallbackText: data.aiPeerReply,
          role: 'opponent_1',
          languageCode: targetSpec.code,
          onEnd: () => setActiveSpeakerName(''),
        });
      } else if (data.aiPeerReply) {
        playVoice({
          text: data.aiPeerReply,
          role: 'opponent_1',
          languageCode: targetSpec.code,
          targetLang: targetSpec.code,
          nativeLang: nativeSpec.code,
          onEnd: () => setActiveSpeakerName(''),
        });
      }
    },
    [bubble?.id, nativeSpec.code, onAwardPoints, profile, strikes, targetSpec.code, userName]
  );

  const submitGDTurn = useCallback(
    async ({ audioBlob = null, text = '' }) => {
      if (isSubmitting || kicked || verdict) return;
      const cleanedText = text.trim();
      if (!audioBlob && !cleanedText) return;

      setIsSubmitting(true);
      setActiveSpeakerName(userName);
      try {
        const payload = {
          bubbleId: bubble?.id,
          guestId: getOrCreateGuestId(),
          city: bubble?.city || profile?.city || 'Jaipur',
          topic: bubble?.topic,
          targetLang: targetSpec.code,
          nativeLang: nativeSpec.code,
          speakerName: userName,
          flagWords: bubble?.flagWords || [],
          maxStrikes,
          currentStrikes: strikes,
          history: turns.slice(-6).map((t) => ({ speaker: t.speaker, role: t.role, text: t.text })),
          aiPeersEnabled: bubble?.aiPeersEnabled !== false,
          userText: cleanedText,
          includeAudio: true,
        };

        let res;
        if (audioBlob) {
          const fd = new FormData();
          fd.append('file', audioBlob, 'gd-turn.webm');
          fd.append('payload', JSON.stringify(payload));
          res = await fetch(`${API_BASE}/api/gd-turn`, { method: 'POST', body: fd });
        } else {
          res = await fetch(`${API_BASE}/api/gd-turn`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
          });
        }
        const data = await res.json();
        await handleTurnResult(data);
      } finally {
        setIsSubmitting(false);
        setTextDraft('');
      }
    },
    [bubble, handleTurnResult, isSubmitting, kicked, maxStrikes, nativeSpec.code, profile?.city, strikes, targetSpec.code, turns, userName, verdict]
  );

  const handleToggleMic = async () => {
    if (kicked || verdict || isSubmitting) return;
    unlockVoiceAudio();
    if (isRecording && mediaRecorderRef.current) {
      playMicChime('stop');
      mediaRecorderRef.current.stop();
      setIsRecording(false);
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const rec = new MediaRecorder(stream);
      chunksRef.current = [];
      rec.ondataavailable = (ev) => {
        if (ev.data.size > 0) chunksRef.current.push(ev.data);
      };
      rec.onstop = () => {
        stream.getTracks().forEach((t) => t.stop());
        const blob = new Blob(chunksRef.current, { type: rec.mimeType || 'audio/webm' });
        if (blob.size > 400) {
          submitGDTurn({ audioBlob: blob });
        }
      };
      mediaRecorderRef.current = rec;
      rec.start();
      playMicChime('start');
      setIsRecording(true);
    } catch {
      setStrikeAlert({
        reason: 'Microphone access denied — you can type your GD point below to test!',
        matchedWord: '',
        coachNote: 'Allow mic permission or type below.',
        kicked: false,
      });
    }
  };

  const handleEndAndCrown = async () => {
    if (isSubmitting) return;
    setIsSubmitting(true);
    try {
      const participants = Object.entries(scores).map(([name, points]) => ({ name, points }));
      const res = await fetch(`${API_BASE}/api/gd-verdict`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          bubbleId: bubble?.id,
          guestId: getOrCreateGuestId(),
          city: bubble?.city || profile?.city || 'Jaipur',
          topic: bubble?.topic,
          speakerName: userName,
          participants,
          history: turns.map((t) => ({ speaker: t.speaker, role: t.role, text: t.text })),
        }),
      });
      const data = await res.json();
      setVerdict(data);
      playCelebrationChime();
      const bonus = Number(data?.bonusPoints || 25);
      onAwardPoints?.(bonus, bonus);
      recordTownhallScore(API_BASE, profile, bonus, bonus);
    } finally {
      setIsSubmitting(false);
    }
  };

  const sortedBoard = Object.entries(scores).sort((a, b) => b[1] - a[1]);

  return (
    <div className="scene-overlay">
      <div className="scene-shell gd-room-shell">
        <header className="scene-header">
          <button type="button" className="back-btn" onClick={onBack}>
            <ArrowLeft size={16} />
            <span>Playground</span>
          </button>

          <div className="scene-header__title">
            <span className="scene-badge">
              <Flame size={14} /> {bubble?.city} GD Bubble
            </span>
            <span className="strike-counter-pill" aria-label={`Strikes: ${strikes} of ${maxStrikes}`}>
              <ShieldAlert size={13} />
              <span>
                {strikes}/{maxStrikes} Strikes
              </span>
            </span>
          </div>

          <div className="scene-header__right">
            {!kicked && !verdict && (
              <button
                type="button"
                className="finish-session-btn"
                onClick={handleEndAndCrown}
                disabled={isSubmitting}
              >
                <Crown size={14} />
                <span>End GD &amp; Crown Winner</span>
              </button>
            )}
          </div>
        </header>

        <div className="mission-strip">
          <span className="mission-strip__label">Topic</span>
          <p>{bubble?.topic}</p>
          {bubble?.flagWords?.length > 0 && (
            <span className="flag-words-chip">
              🚫 Avoid: {bubble.flagWords.join(', ')}
            </span>
          )}
        </div>

        <div className="gd-room-grid">
          {/* Left: Glowing Speakers & AI Judge Scoreboard */}
          <aside className="gd-room-sidebar">
            <div className="gd-avatars-card">
              <span className="eyebrow">
                <Users size={12} /> Active Table
              </span>
              <div className="gd-avatars-list">
                <div className={`gd-avatar-pill ${activeSpeakerName === userName ? 'is-speaking' : ''}`}>
                  <span className="gd-avatar-circle is-you">{userName[0]?.toUpperCase() || 'Y'}</span>
                  <div>
                    <strong>{userName} (You)</strong>
                    <small>{scores[userName] || 0} GD pts</small>
                  </div>
                </div>
                {bubble?.aiPeersEnabled !== false &&
                  ROOMMATE_AVATARS.slice(0, 3).map((peer) => (
                    <div
                      key={peer.name}
                      className={`gd-avatar-pill ${activeSpeakerName === peer.name ? 'is-speaking' : ''}`}
                    >
                      <span className="gd-avatar-circle">{peer.badge}</span>
                      <div>
                        <strong>{peer.name}</strong>
                        <small>{peer.role}</small>
                      </div>
                    </div>
                  ))}
              </div>
            </div>

            {lastJudge && (
              <div className="gd-judge-card">
                <span className="eyebrow">
                  <Sparkles size={12} /> AI Judge Score (+{lastJudge.points} GD pts)
                </span>
                <div className="gd-breakdown-row">
                  <span>Substance {lastJudge.breakdown?.substance || 7}/10</span>
                  <span>Fluency {lastJudge.breakdown?.fluency || 7}/10</span>
                  <span>Etiquette {lastJudge.breakdown?.etiquette || 8}/10</span>
                </div>
                <p>{lastJudge.judgeNote}</p>
              </div>
            )}

            <div className="gd-scoreboard-card">
              <span className="eyebrow">
                <Award size={12} /> Room Scoreboard
              </span>
              <ul>
                {sortedBoard.map(([name, pts]) => (
                  <li key={name}>
                    <span>{name}</span>
                    <strong>{pts} pts</strong>
                  </li>
                ))}
              </ul>
            </div>
          </aside>

          {/* Right: Live Transcript + Strike Receipt + Controls */}
          <div className="scene-chat-pane">
            {strikeAlert && (
              <div className={`strike-banner ${strikeAlert.kicked ? 'is-kicked' : ''}`} role="alert">
                <ShieldAlert size={18} />
                <div>
                  <strong>
                    {strikeAlert.kicked
                      ? `Auto-Kicked (${strikes}/${maxStrikes} Strikes)`
                      : `Host Moderation Strike (${strikes}/${maxStrikes})`}
                  </strong>
                  <p>{strikeAlert.coachNote || strikeAlert.reason}</p>
                </div>
              </div>
            )}

            {verdict ? (
              <div className="gd-verdict-card">
                <span className="done-badge-lg">
                  <Crown size={16} /> GD Complete · +{verdict.bonusPoints || 25} Bonus Townhall Pts!
                </span>
                <h2>Winner: {verdict.topSpeaker}</h2>
                <p>{verdict.summary}</p>
                <div className="report-feedback">
                  <div>
                    <label>Your Strength</label>
                    <p>{verdict.personalStrength}</p>
                  </div>
                  <div>
                    <label>Next Round Tip</label>
                    <p>{verdict.nextFocus}</p>
                  </div>
                </div>
                <button type="button" className="primary-cta" onClick={onBack}>
                  Back to City Playground &amp; Townhall →
                </button>
              </div>
            ) : kicked ? (
              <div className="gd-verdict-card is-kicked-receipt">
                <ShieldAlert size={28} />
                <h2>Moderation Receipt: Removed from Bubble</h2>
                <p>
                  The Host Flag Guard triggered {maxStrikes}/{maxStrikes} strikes ({strikeAlert?.reason}). No points were
                  added for the flagged turn, and your mic is locked for this room.
                </p>
                <button type="button" className="primary-cta" onClick={onBack}>
                  Return to City Playground
                </button>
              </div>
            ) : (
              <>
                <div className="chat-feed">
                  {turns.map((t, i) => (
                    <div
                      key={`${t.id || 'turn'}-${i}`}
                      className={`chat-bubble ${
                        t.role === 'user' ? 'chat-bubble--user' : t.flagged ? 'is-flagged-turn' : 'chat-bubble--npc'
                      }`}
                    >
                      <div className="chat-bubble__meta">
                        <span>{t.speaker}</span>
                        {t.pointsAwarded > 0 && <em className="gd-pts-tag">+{t.pointsAwarded} GD pts</em>}
                      </div>
                      <p>{t.text}</p>
                    </div>
                  ))}
                  <div ref={feedEndRef} />
                </div>

                <div className="gd-controls-bar">
                  <button
                    type="button"
                    className={`mic-btn ${isRecording ? 'is-recording' : ''}`}
                    onClick={handleToggleMic}
                    disabled={isSubmitting}
                  >
                    {isRecording ? <Square size={17} /> : <Mic size={17} />}
                    <span>{isRecording ? 'Tap to Send Voice' : isSubmitting ? 'Judging...' : 'Tap to Speak'}</span>
                  </button>

                  <form
                    className="gd-text-fallback-form"
                    onSubmit={(e) => {
                      e.preventDefault();
                      submitGDTurn({ text: textDraft });
                    }}
                  >
                    <input
                      type="text"
                      className="v-input"
                      placeholder={`Or type in ${targetSpec.name}...`}
                      value={textDraft}
                      onChange={(e) => setTextDraft(e.target.value)}
                      disabled={isSubmitting || isRecording}
                    />
                    <button
                      type="submit"
                      className="ghost-btn"
                      disabled={isSubmitting || !textDraft.trim()}
                      aria-label="Send GD point"
                    >
                      <Send size={15} />
                    </button>
                  </form>
                </div>
              </>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
