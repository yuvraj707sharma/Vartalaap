import { useEffect, useRef, useState } from 'react';
import { Mic, Sparkles, Square, Trash2, Volume2 } from 'lucide-react';
import { ALL_LANGUAGES, JAIPUR_LOCATIONS, TOPIC_MODULES, findLanguage } from '../scene/locations';
import { startWavSampleRecorder } from '../utils/wavRecorder';
import { playVoice, unlockVoiceAudio } from '../utils/voice';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function SkillHub({
  profile,
  onOpenJaipur,
  onSelectTopicModule,
  onOpenProfile,
  onOpenLeitner,
  dueReviewCount = 0,
}) {
  const nativeObj = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetObj = findLanguage(profile?.targetLang, 'en-IN');
  const completedJaipur = JAIPUR_LOCATIONS.filter((l) => profile?.completedIds?.includes(l.id)).length;

  const publicSpeaking = TOPIC_MODULES.find((m) => m.id === 'public_speaking');
  const debate = TOPIC_MODULES.find((m) => m.id === 'debate');
  const learnSkill = TOPIC_MODULES.find((m) => m.id === 'learn_skill');

  return (
    <section className="skill-hub" aria-label="Vartalaap Skill Gym">
      <header className="skill-hub__hero">
        <div className="skill-hub__greeting-block">
          <span className="eyebrow">Vartalaap 2.0 · Live Voice Gym</span>
          <h1>Hey {profile?.name || 'Learner'}, what do you want to level up today?</h1>
          <p>
            Speaking <strong>{targetObj.name}</strong> with live rescue in <strong>{nativeObj.name}</strong>. Pick a
            live room below — zero scripts, real pushback.
          </p>
        </div>

        <button
          type="button"
          className="lang-pair-btn"
          onClick={onOpenProfile}
          title="Change your comfort or practice language"
        >
          <span className="lang-pair-btn__pair">
            {nativeObj.short} → {targetObj.short}
          </span>
          <span className="lang-pair-btn__edit">Edit languages</span>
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

      <div className="bento-grid">
        <button
          type="button"
          className="bento-card bento-card--hero"
          onClick={onOpenJaipur}
        >
          <div className="bento-card__meta">
            <span className="bento-pill bento-pill--terracotta">Jaipur 3D Map · 3 Scenes</span>
            <span className="bento-progress">{completedJaipur}/{JAIPUR_LOCATIONS.length} done</span>
          </div>
          <div className="bento-card__body">
            <h2>Everyday Situations</h2>
            <p>
              Step into the <strong>Chai &amp; Café</strong>, <strong>IT Office</strong>, or <strong>City Park</strong>{' '}
              in interactive 3D and handle unexpected real-world twists in {targetObj.name}.
            </p>
          </div>
          <div className="bento-card__thumb">
            <img src="/scenes/city-map.svg" alt="Isometric 3D map of Jaipur practice spots" loading="eager" />
          </div>
          <span className="bento-card__cta">Explore City Map →</span>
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
      </div>
    </section>
  );
}

export function ProfilePanel({ profile, onUpdateProfile, onResetOnboarding }) {
  const nativeObj = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetObj = findLanguage(profile?.targetLang, 'en-IN');

  const [isRecordingClone, setIsRecordingClone] = useState(false);
  const [cloneSeconds, setCloneSeconds] = useState(0);
  const [isUploadingClone, setIsUploadingClone] = useState(false);
  const [cloneStatus, setCloneStatus] = useState('');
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
            <strong>{profile?.points || 0}</strong>
            <span>Skill Points</span>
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
