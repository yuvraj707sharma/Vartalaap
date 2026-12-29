import { useEffect, useRef, useState } from 'react';
import { Bookmark, BookOpen, Check, Crown, GraduationCap, MapPin, Mic, RefreshCw, Send, Sparkles, Square, Trash2, Users, Volume2 } from 'lucide-react';
import { ALL_LANGUAGES, JAIPUR_LOCATIONS, LANGUAGE_CURRICULUM, POPULAR_CITIES, TOPIC_MODULES, advanceCityImageFallback, findLanguage, getCityMapMeta, getRankInfo } from '../scene/locations';
import { startWavSampleRecorder } from '../utils/wavRecorder';
import { playVoice, unlockVoiceAudio } from '../utils/voice';
import { claimLocalAccount } from '../utils/playgroundClient';
import { playFluentChime, playPowerupDing, playStrikeBuzzer } from '../utils/ambience';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function SkillHub({
  profile,
  onOpenJaipur,
  onOpenPlayground,
  onSelectTopicModule,
  onStartLangLevel,
  onSavePhrase,
  onAwardXp,
  onOpenProfile,
  onOpenLeitner,
  dueReviewCount = 0,
}) {
  const nativeObj = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetObj = findLanguage(profile?.targetLang, 'en-IN');
  const completedJaipur = JAIPUR_LOCATIONS.filter((l) => profile?.completedIds?.includes(l.id)).length;
  const rank = getRankInfo(profile?.xp || profile?.points || 0);
  const cityMeta = getCityMapMeta(profile?.city || 'Jaipur');

  const publicSpeaking = TOPIC_MODULES.find((m) => m.id === 'public_speaking');
  const debate = TOPIC_MODULES.find((m) => m.id === 'debate');
  const learnSkill = TOPIC_MODULES.find((m) => m.id === 'learn_skill');

  // Word of the Day + Pronunciation Clarity Drill state
  const [wordOffset, setWordOffset] = useState(0);
  const [vocabEntry, setVocabEntry] = useState(null);
  const [vocabCheck, setVocabCheck] = useState(null);
  const [isCheckingVocab, setIsCheckingVocab] = useState(false);
  const [isRecordingVocab, setIsRecordingVocab] = useState(false);
  const [savedVocabNotice, setSavedVocabNotice] = useState(false);
  const [showVocabText, setShowVocabText] = useState(false);
  const [vocabDraft, setVocabDraft] = useState('');
  const vocabRecRef = useRef(null);
  const vocabChunksRef = useRef([]);

  const submitVocabText = async (typedText) => {
    const cleaned = (typedText || '').trim();
    if (!vocabEntry?.word || !cleaned || isCheckingVocab) return;
    setIsCheckingVocab(true);
    try {
      const res = await fetch(`${API_BASE}/api/vocab-check`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          targetWord: vocabEntry.word,
          userText: cleaned,
          nativeLang: nativeObj.code,
          targetLang: targetObj.code,
        }),
      });
      const result = await res.json();
      setVocabCheck(result);
      if (result?.clear) {
        playPowerupDing();
        onAwardXp?.(result.pointsAwarded || 10);
      } else {
        playStrikeBuzzer();
      }
      setVocabDraft('');
    } finally {
      setIsCheckingVocab(false);
    }
  };

  useEffect(() => {
    let active = true;
    setVocabCheck(null);
    setSavedVocabNotice(false);
    fetch(
      `${API_BASE}/api/vocab-daily?nativeLang=${encodeURIComponent(nativeObj.code)}&targetLang=${encodeURIComponent(targetObj.code)}&offset=${wordOffset}`
    )
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        if (active && d?.word) setVocabEntry(d);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [nativeObj.code, targetObj.code, wordOffset]);

  const handleHearVocab = () => {
    if (!vocabEntry?.word) return;
    unlockVoiceAudio();
    playVoice({
      text: `${vocabEntry.word}. ${vocabEntry.exampleTarget || ''}`,
      role: 'npc',
      languageCode: targetObj.code,
      nativeLang: nativeObj.code,
      targetLang: targetObj.code,
    });
  };

  const handleToggleVocabMic = async () => {
    if (!vocabEntry?.word || isCheckingVocab) return;
    unlockVoiceAudio();
    if (isRecordingVocab && vocabRecRef.current) {
      vocabRecRef.current.stop();
      setIsRecordingVocab(false);
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const rec = new MediaRecorder(stream);
      vocabChunksRef.current = [];
      rec.ondataavailable = (ev) => {
        if (ev.data.size > 0) vocabChunksRef.current.push(ev.data);
      };
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop());
        const blob = new Blob(vocabChunksRef.current, { type: (rec.mimeType || 'audio/webm').split(';')[0] });
        if (blob.size < 350) return;
        setIsCheckingVocab(true);
        try {
          const fd = new FormData();
          fd.append('file', blob, 'vocab.webm');
          fd.append(
            'payload',
            JSON.stringify({
              targetWord: vocabEntry.word,
              nativeLang: nativeObj.code,
              targetLang: targetObj.code,
            })
          );
          const res = await fetch(`${API_BASE}/api/vocab-check`, { method: 'POST', body: fd });
          const result = await res.json();
          setVocabCheck(result);
          if (result?.clear) {
            playPowerupDing();
            onAwardXp?.(result.pointsAwarded || 10);
          } else {
            playStrikeBuzzer();
          }
        } finally {
          setIsCheckingVocab(false);
        }
      };
      vocabRecRef.current = rec;
      rec.start();
      setIsRecordingVocab(true);
    } catch {
      setShowVocabText(true);
      setVocabCheck({
        clear: false,
        feedback: 'Microphone unavailable — type the word below to test the clarity breakdown.',
        parts: [],
      });
    }
  };

  return (
    <section className="skill-hub" aria-label="Vartalaap Skill Gym">
      <header className="skill-hub__hero">
        <div className="skill-hub__greeting-block">
          <span className="eyebrow">
            {rank.current.badge} {rank.current.name} · {profile?.city || 'Jaipur'}
          </span>
          <h1>Hey {profile?.name || 'Learner'}, what do you want to level up today?</h1>
          <p>
            Speaking <strong>{targetObj.name}</strong> with live rescue in <strong>{nativeObj.name}</strong>. Pick a
            live room below — zero scripts, real pushback.
          </p>
          <div className="rank-progress-strip" aria-label={`Rank progress: ${rank.xp} XP`}>
            <div className="rank-progress-strip__labels">
              <span>
                <strong>{rank.xp} XP</strong> · GD {profile?.gdPoints || 0} pts
              </span>
              <span>
                {rank.next ? `${rank.xpToNext} XP to ${rank.next.badge} ${rank.next.name}` : 'Max Rank Reached!'}
              </span>
            </div>
            <div className="rank-progress-strip__track">
              <div className="rank-progress-strip__fill" style={{ width: `${rank.progressPct}%` }} />
            </div>
          </div>
        </div>

        <button
          type="button"
          className="lang-pair-btn"
          onClick={onOpenProfile}
          title="Change your city, comfort or practice language"
        >
          <span className="lang-pair-btn__pair">
            {nativeObj.short} → {targetObj.short}
          </span>
          <span className="lang-pair-btn__edit">{profile?.city || 'Jaipur'} · Edit</span>
        </button>
      </header>

      {dueReviewCount > 0 && (
        <button type="button" className="due-warmup-banner" onClick={onOpenLeitner}>
          <span>
            🧠 <strong>{dueReviewCount} saved phrase{dueReviewCount > 1 ? 's' : ''}</strong> due for 2-min practice
          </span>
          <span className="due-warmup-banner__cta">Practice now →</span>
        </button>
      )}

      {/* Daily Vocab & Sound Clarity Drill + Structured Basic -> Advanced Path */}
      <div className="learning-boosters-grid">
        {vocabEntry && (
          <section className="vocab-daily-card" aria-label="Word of the day and pronunciation drill">
            <div className="vocab-daily-card__head">
              <span className="eyebrow">
                <BookOpen size={12} /> Word of the Day · {vocabEntry.partOfSpeech}
              </span>
              <button
                type="button"
                className="vocab-next-btn"
                onClick={() => setWordOffset((o) => o + 1)}
                title="Try another vocabulary word"
              >
                <RefreshCw size={12} /> Next Word
              </button>
            </div>

            <div className="vocab-daily-card__word-row">
              <div>
                <h2>{vocabEntry.word}</h2>
                <small className="vocab-phonetic">/{vocabEntry.phonetic}/</small>
              </div>
              <button type="button" className="hear-btn" onClick={handleHearVocab}>
                <Volume2 size={14} /> Hear It
              </button>
            </div>

            <p className="vocab-meaning-native">
              <strong>{nativeObj.short}:</strong> {vocabEntry.meaningNative}
            </p>
            <p className="vocab-example-line">&ldquo;{vocabEntry.exampleTarget}&rdquo;</p>
            {vocabEntry.tipNative && <small className="vocab-tip-line">💡 {vocabEntry.tipNative}</small>}

            <div className="vocab-actions-row">
              <button
                type="button"
                className={`primary-btn vocab-mic-btn ${isRecordingVocab ? 'is-recording-btn' : ''}`}
                onClick={handleToggleVocabMic}
                disabled={isCheckingVocab}
              >
                {isRecordingVocab ? <Square size={14} /> : <Mic size={14} />}
                <span>
                  {isCheckingVocab
                    ? 'Checking...'
                    : isRecordingVocab
                      ? 'Tap to Check Word'
                      : 'Say & Check Word'}
                </span>
              </button>

              <button
                type="button"
                className="ghost-btn"
                onClick={() => {
                  onSavePhrase?.({
                    english: `${vocabEntry.word} — ${vocabEntry.exampleTarget}`,
                    hindi: vocabEntry.meaningNative,
                    sceneTitle: 'Word of the Day',
                  });
                  playFluentChime();
                  setSavedVocabNotice(true);
                }}
              >
                {savedVocabNotice ? <Check size={14} /> : <Bookmark size={14} />}
                <span>{savedVocabNotice ? 'Saved' : 'Save'}</span>
              </button>

              <button
                type="button"
                className="vocab-next-btn"
                onClick={() => setShowVocabText((v) => !v)}
              >
                {showVocabText ? 'Hide Input' : 'Type to Test'}
              </button>
            </div>

            {showVocabText && (
              <form
                className="vocab-text-fallback-form"
                onSubmit={(e) => {
                  e.preventDefault();
                  submitVocabText(vocabDraft);
                }}
              >
                <input
                  type="text"
                  className="v-input"
                  placeholder={`Type "${vocabEntry.word}" (no mic mode)...`}
                  value={vocabDraft}
                  onChange={(e) => setVocabDraft(e.target.value)}
                  disabled={isCheckingVocab}
                />
                <button
                  type="submit"
                  className="ghost-btn"
                  disabled={isCheckingVocab || !vocabDraft.trim()}
                  aria-label="Submit typed word check"
                >
                  <Send size={14} />
                </button>
              </form>
            )}

            {vocabCheck && (
              <div className={`vocab-check-result ${vocabCheck.clear ? 'is-clear' : 'is-retry'}`}>
                <p>
                  <strong>{vocabCheck.feedback}</strong>{' '}
                  {vocabCheck.accuracyPct > 0 ? `(${vocabCheck.accuracyPct}% clear)` : ''}
                </p>
                {vocabCheck.parts?.length > 0 && (
                  <div className="vocab-parts-row" aria-label="Sound clarity breakdown">
                    {vocabCheck.parts.map((pt, idx) => (
                      <span
                        key={idx}
                        className={`word-check-pill ${pt.status === 'clear' ? 'is-clear' : 'is-missed'}`}
                      >
                        {pt.text}
                      </span>
                    ))}
                  </div>
                )}
                {vocabCheck.tip && <small>{vocabCheck.tip}</small>}
              </div>
            )}
          </section>
        )}

        <section className="lang-ladder-card" aria-label="Basic to advanced language path">
          <div className="lang-ladder-card__head">
            <span className="eyebrow">
              <GraduationCap size={12} /> Guided Real-Life Path
            </span>
            <h2>
              Learn {targetObj.name}: Basic → Advanced
            </h2>
            <p>
              New to {targetObj.name}? Start at Level 1 — your AI Coach teaches from {nativeObj.name} inside real street,
              café, and workplace scenes.
            </p>
          </div>
          <div className="lang-level-grid">
            {LANGUAGE_CURRICULUM.map((lvl) => (
              <button
                key={lvl.id}
                type="button"
                className="lang-level-btn"
                onClick={() => onStartLangLevel?.(lvl)}
              >
                <span className="lang-level-btn__badge">{lvl.badge}</span>
                <strong>{lvl.title}</strong>
                <small>{lvl.subtitle}</small>
              </button>
            ))}
          </div>
        </section>
      </div>

      <div className="bento-grid">
        <button
          type="button"
          className="bento-card bento-card--hero"
          onClick={onOpenJaipur}
        >
          <div className="bento-card__meta">
            <span className="bento-pill bento-pill--terracotta">{cityMeta.city} 3D Map · 3 Scenes</span>
            <span className="bento-progress">{completedJaipur}/{JAIPUR_LOCATIONS.length} done</span>
          </div>
          <div className="bento-card__body">
            <h2>Everyday Situations ({cityMeta.city})</h2>
            <p>
              Step into <strong>{cityMeta.flavor.cafe}</strong>, <strong>{cityMeta.flavor.office}</strong>, or{' '}
              <strong>{cityMeta.flavor.park}</strong> and handle unexpected real-world twists in {targetObj.name}.
            </p>
          </div>
          <div className="bento-card__thumb">
            <img
              key={cityMeta.slug}
              src={cityMeta.primarySrc}
              alt={`Isometric 3D map of ${cityMeta.city} practice spots`}
              loading="eager"
              onError={(e) => advanceCityImageFallback(e.currentTarget, cityMeta.candidates)}
            />
          </div>
          <span className="bento-card__cta">Explore {cityMeta.city} Map →</span>
        </button>

        {publicSpeaking && (
          <button
            type="button"
            className="bento-card bento-card--stage"
            onClick={() => onSelectTopicModule(publicSpeaking)}
          >
            <div className="bento-card__meta">
              <span className="bento-pill bento-pill--violet">Auditorium + Crowd Audio</span>
            </div>
            <div className="bento-card__body">
              <h2>Public Speaking Stage</h2>
              <p>{publicSpeaking.description}</p>
            </div>
            <span className="bento-card__cta">Pick your topic →</span>
          </button>
        )}

        {debate && (
          <button
            type="button"
            className="bento-card bento-card--debate"
            onClick={() => onSelectTopicModule(debate)}
          >
            <div className="bento-card__meta">
              <span className="bento-pill bento-pill--crimson">Multi-Gender Debaters</span>
            </div>
            <div className="bento-card__body">
              <h2>Live Debate Arena</h2>
              <p>{debate.description}</p>
            </div>
            <span className="bento-card__cta">Enter Debate →</span>
          </button>
        )}

        {learnSkill && (
          <button
            type="button"
            className="bento-card bento-card--learn"
            onClick={() => onSelectTopicModule(learnSkill)}
          >
            <div className="bento-card__meta">
              <span className="bento-pill bento-pill--teal">Desi Kid-to-Kid ELI5</span>
            </div>
            <div className="bento-card__body">
              <h2>Learn Any New Skill</h2>
              <p>{learnSkill.description}</p>
            </div>
            <span className="bento-card__cta">Ask Buddy Golu →</span>
          </button>
        )}

        <button
          type="button"
          className="bento-card bento-card--playground"
          onClick={onOpenPlayground}
        >
          <div className="bento-card__meta">
            <span className="bento-pill bento-pill--amber">
              <Users size={12} /> {profile?.city || 'Jaipur'} Live GD Bubbles
            </span>
            <span className="bento-progress">
              <Crown size={13} /> Townhall
            </span>
          </div>
          <div className="bento-card__body">
            <h2>City Playground &amp; Townhall</h2>
            <p>
              Jump into glowing GD rooms in <strong>{profile?.city || 'Jaipur'}</strong> with AI roommates, real-time
              host flag-word guard, AI Judge scoring &amp; the City Hall of Fame.
            </p>
          </div>
          <span className="bento-card__cta">Enter City Playground →</span>
        </button>
      </div>
    </section>
  );
}

export function ProfilePanel({ profile, onUpdateProfile, onResetOnboarding }) {
  const nativeObj = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetObj = findLanguage(profile?.targetLang, 'en-IN');
  const rank = getRankInfo(profile?.xp || profile?.points || 0);

  const [isRecordingClone, setIsRecordingClone] = useState(false);
  const [cloneSeconds, setCloneSeconds] = useState(0);
  const [isUploadingClone, setIsUploadingClone] = useState(false);
  const [cloneStatus, setCloneStatus] = useState('');
  const [claimEmail, setClaimEmail] = useState(profile?.accountEmail || '');
  const [claimMessage, setClaimMessage] = useState('');
  const [customCityInput, setCustomCityInput] = useState(
    POPULAR_CITIES.includes(profile?.city) ? '' : profile?.city || ''
  );
  const wavRecRef = useRef(null);
  const timerRef = useRef(null);

  useEffect(() => () => {
    clearInterval(timerRef.current);
  }, []);

  const stopAndCreateClone = async () => {
    if (!wavRecRef.current) return;
    clearInterval(timerRef.current);
    setIsRecordingClone(false);
    setIsUploadingClone(true);
    setCloneStatus('Creating your Voice Twin via Sarvam Instant Voice Cloning...');
    try {
      const { wavBlob, durationSec } = await wavRecRef.current.stop();
      wavRecRef.current = null;
      if (durationSec < 4 || wavBlob.size < 4000) {
        setCloneStatus('Recording too short — please speak clearly for 8–12 seconds.');
        return;
      }
      const fd = new FormData();
      fd.append('file', wavBlob, 'voice-twin.wav');
      fd.append('name', `${profile?.name || 'Learner'} Voice Twin`);
      fd.append('language', profile?.targetLang || 'en-IN');
      const res = await fetch(`${API_BASE}/api/voice-clone`, { method: 'POST', body: fd });
      const data = await res.json();
      if (!res.ok || !data?.voiceId) {
        throw new Error(data?.error || 'Could not clone voice right now');
      }
      onUpdateProfile({ clonedVoiceId: data.voiceId, useVoiceClone: true });
      setCloneStatus('Voice Twin ready! Tap Preview below to hear yourself.');
    } catch (err) {
      setCloneStatus(err?.message || 'Voice cloning unavailable — standard Bulbul voices remain active.');
    } finally {
      setIsUploadingClone(false);
    }
  };

  const handleToggleRecordClone = async () => {
    if (isRecordingClone) {
      await stopAndCreateClone();
      return;
    }
    setCloneStatus('');
    try {
      const rec = await startWavSampleRecorder();
      wavRecRef.current = rec;
      setCloneSeconds(0);
      setIsRecordingClone(true);
      timerRef.current = setInterval(() => {
        setCloneSeconds((s) => {
          if (s + 1 >= 12) {
            stopAndCreateClone();
            return 12;
          }
          return s + 1;
        });
      }, 1000);
    } catch {
      setCloneStatus('Microphone access needed to record a 10-second voice sample.');
    }
  };

  const handlePreviewClone = () => {
    if (!profile?.clonedVoiceId) return;
    unlockVoiceAudio();
    playVoice({
      text: `Hello ${profile?.name || 'friend'}! This is your fluent Voice Twin ready to coach you!`,
      role: 'clone_preview',
      languageCode: profile?.targetLang || 'en-IN',
      nativeLang: profile?.nativeLang || 'hi-IN',
      targetLang: profile?.targetLang || 'en-IN',
      clonedVoiceId: profile.clonedVoiceId,
      useVoiceClone: true,
    });
  };

  const handleDeleteClone = async () => {
    const id = profile?.clonedVoiceId;
    onUpdateProfile({ clonedVoiceId: '', useVoiceClone: false });
    setCloneStatus('Removed Voice Twin. Standard Bulbul AI Coach restored.');
    if (id) {
      try {
        await fetch(`${API_BASE}/api/voice-clone?voiceId=${encodeURIComponent(id)}`, { method: 'DELETE' });
      } catch {
        // best-effort cleanup
      }
    }
  };

  return (
    <section className="profile-panel" aria-label="Learner profile and language preferences">
      <div className="profile-card">
        <span className="eyebrow">Learner Profile</span>
        <h1>{profile?.name || 'Learner'}&apos;s Language Setup</h1>
        <p className="profile-sub">
          Update your mother tongue ({nativeObj.name}) or target practice language ({targetObj.name}) anytime. Changes take
          effect immediately across voice, coach, and topic grounding.
        </p>

        <div className="profile-stats-row">
          <div className="profile-stat">
            <strong>
              {rank.current.badge} {rank.xp}
            </strong>
            <span>{rank.current.name} (XP)</span>
          </div>
          <div className="profile-stat">
            <strong>{profile?.gdPoints || 0}</strong>
            <span>Townhall GD Pts</span>
          </div>
          <div className="profile-stat">
            <strong>{profile?.completedIds?.length || 0}</strong>
            <span>Scenes Cleared</span>
          </div>
          <div className="profile-stat">
            <strong>{profile?.savedPhrases?.length || 0}</strong>
            <span>Saved Phrases</span>
          </div>
        </div>

        <div className="rank-progress-strip" style={{ marginBottom: '18px' }}>
          <div className="rank-progress-strip__labels">
            <span>Rank Progress</span>
            <span>{rank.next ? `${rank.xpToNext} XP to ${rank.next.badge} ${rank.next.name}` : 'Top Rank Unlocked'}</span>
          </div>
          <div className="rank-progress-strip__track">
            <div className="rank-progress-strip__fill" style={{ width: `${rank.progressPct}%` }} />
          </div>
        </div>

        <div className="profile-field-group">
          <label className="field-label" htmlFor="profile-name-edit">
            Display Name
          </label>
          <input
            id="profile-name-edit"
            type="text"
            className="v-input"
            value={profile?.name || ''}
            maxLength={32}
            onChange={(e) => onUpdateProfile({ name: e.target.value })}
          />
        </div>

        <div className="profile-field-group">
          <span className="field-label">
            <MapPin size={13} style={{ verticalAlign: 'text-bottom', marginRight: 4 }} />
            Your City ({profile?.city || 'Jaipur'})
          </span>
          <div className="city-chip-grid">
            {POPULAR_CITIES.map((c) => {
              const active = (profile?.city || 'Jaipur') === c && !customCityInput.trim();
              return (
                <button
                  key={c}
                  type="button"
                  className={`city-chip ${active ? 'is-selected' : ''}`}
                  onClick={() => {
                    setCustomCityInput('');
                    onUpdateProfile({ city: c });
                  }}
                >
                  {c}
                </button>
              );
            })}
          </div>
          <input
            type="text"
            className="v-input"
            style={{ marginTop: '8px' }}
            placeholder="Or enter a custom city..."
            maxLength={32}
            value={customCityInput}
            onChange={(e) => {
              setCustomCityInput(e.target.value);
              if (e.target.value.trim()) {
                onUpdateProfile({ city: e.target.value.trim() });
              }
            }}
          />
        </div>

        <div className="profile-field-group">
          <label className="field-label" htmlFor="profile-claim-email">
            Save Townhall Rank (Optional Email Link — Guest-First, Zero Password Needed)
          </label>
          <div className="claim-account-row">
            <input
              id="profile-claim-email"
              type="email"
              className="v-input"
              placeholder="you@example.com"
              value={claimEmail}
              onChange={(e) => setClaimEmail(e.target.value)}
            />
            <button
              type="button"
              className="ghost-btn"
              onClick={async () => {
                try {
                  const res = await claimLocalAccount(API_BASE, profile, claimEmail);
                  onUpdateProfile({ accountEmail: res.email });
                  setClaimMessage(`Linked Townhall badge to ${res.email}`);
                } catch (err) {
                  setClaimMessage(err?.message || 'Enter a valid email');
                }
              }}
            >
              {profile?.accountEmail ? 'Update Email' : 'Save Rank'}
            </button>
          </div>
          {claimMessage && <small className="claim-status-text">{claimMessage}</small>}
        </div>

        <div className="profile-field-group">
          <span className="field-label">Mother Tongue / Coach Language ({nativeObj.name})</span>
          <div className="lang-grid lang-grid--compact">
            {ALL_LANGUAGES.map((lang) => (
              <button
                key={lang.code}
                type="button"
                className={`lang-tile ${profile?.nativeLang === lang.code ? 'is-selected' : ''}`}
                onClick={() => onUpdateProfile({ nativeLang: lang.code, coachLang: lang.code })}
              >
                <span className="lang-tile__native">{lang.native}</span>
                <span className="lang-tile__name">{lang.name}</span>
              </button>
            ))}
          </div>
        </div>

        <div className="profile-field-group">
          <span className="field-label">Language You Are Practising ({targetObj.name})</span>
          <div className="lang-grid lang-grid--compact">
            {ALL_LANGUAGES.map((lang) => (
              <button
                key={lang.code}
                type="button"
                className={`lang-tile ${profile?.targetLang === lang.code ? 'is-selected' : ''}`}
                onClick={() => onUpdateProfile({ targetLang: lang.code })}
              >
                <span className="lang-tile__native">{lang.native}</span>
                <span className="lang-tile__name">{lang.name}</span>
              </button>
            ))}
          </div>
        </div>

        {/* Optional Sarvam Instant Voice Cloning Card ("Hear Your Future Fluent Self") */}
        <div className="voice-twin-card">
          <div className="voice-twin-card__head">
            <div>
              <span className="eyebrow">
                <Sparkles size={11} /> Sarvam Instant Voice Cloning (Optional)
              </span>
              <h3>My Fluent Voice Twin</h3>
            </div>
            {profile?.clonedVoiceId && (
              <label className="voice-twin-toggle">
                <input
                  type="checkbox"
                  checked={Boolean(profile?.useVoiceClone)}
                  onChange={(e) => onUpdateProfile({ useVoiceClone: e.target.checked })}
                />
                <span>{profile?.useVoiceClone ? 'Active in Coach' : 'Paused'}</span>
              </label>
            )}
          </div>
          <p className="voice-twin-sub">
            Record 10 seconds of your own voice so your AI Coach speaks tips &amp; target replies in your own fluent voice. Standard Bulbul voices stay ready automatically as fallback.
          </p>
          <div className="voice-twin-sample-script">
            <small>Read aloud clearly (~10 sec):</small>
            <p>
              &ldquo;Hi, I am {profile?.name || 'a learner'}. I enjoy practicing real conversations clearly and confidently every single day.&rdquo;
            </p>
          </div>

          <div className="voice-twin-controls">
            <button
              type="button"
              className={`primary-btn ${isRecordingClone ? 'is-recording-btn' : ''}`}
              disabled={isUploadingClone}
              onClick={handleToggleRecordClone}
            >
              {isRecordingClone ? <Square size={15} /> : <Mic size={16} />}
              <span>
                {isUploadingClone
                  ? 'Cloning Voice...'
                  : isRecordingClone
                    ? `Stop & Clone (${cloneSeconds}s / 12s)`
                    : profile?.clonedVoiceId
                      ? 'Re-record 10s Sample'
                      : 'Record 10s Voice Sample'}
              </span>
            </button>

            {profile?.clonedVoiceId && (
              <>
                <button type="button" className="ghost-btn" onClick={handlePreviewClone}>
                  <Volume2 size={15} />
                  <span>Preview</span>
                </button>
                <button
                  type="button"
                  className="ghost-btn"
                  onClick={handleDeleteClone}
                  aria-label="Remove voice clone"
                >
                  <Trash2 size={15} />
                </button>
              </>
            )}
          </div>
          {cloneStatus && <p className="voice-twin-status">{cloneStatus}</p>}
        </div>

        <div className="profile-actions">
          <button type="button" className="ghost-btn" onClick={onResetOnboarding}>
            Re-run 3-Step Welcome
          </button>
        </div>
      </div>
    </section>
  );
}
