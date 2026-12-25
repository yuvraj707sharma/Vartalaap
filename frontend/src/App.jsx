import { useCallback, useEffect, useRef, useState } from 'react';
import { Bookmark, ChevronDown, HelpCircle, Languages, RotateCcw, Trophy } from 'lucide-react';
import CityMapStage from './components/CityMapStage.jsx';
import SkillCityStage from './components/SkillCityStage.jsx';
import SkillPickerModal from './components/SkillPickerModal.jsx';
import AnimatedGuideOverlay from './components/AnimatedGuideOverlay.jsx';
import ConversationScene from './components/ConversationScene.jsx';
import SavedPhrasesModal from './components/SavedPhrasesModal.jsx';
import RealLifeChallengeModal from './components/RealLifeChallengeModal.jsx';
import {
  COACH_LANGUAGES,
  JAIPUR_LOCATIONS,
  SKILLS,
  STUDIO_LOCATIONS,
  createSessionScenario,
} from './scene/locations.js';
import { prefetchVoice, unlockVoiceAudio } from './utils/voice.js';
import './App.css';

const STORAGE_KEY = 'vartalaap_profile_v2';
const REAL_LIFE_MINUTES_MS = 12 * 60 * 1000;

function loadProfile() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) return JSON.parse(raw);
  } catch {
    // Ignore storage issues
  }
  return {
    points: 0,
    completedIds: [],
    savedPhrases: [],
    selectedSkillId: null,
    seenGuide: false,
  };
}

export default function App() {
  const [profile, setProfile] = useState(loadProfile);
  const [showSkillPicker, setShowSkillPicker] = useState(() => !loadProfile().selectedSkillId);
  const [showGuide, setShowGuide] = useState(false);
  const [showSavedModal, setShowSavedModal] = useState(false);
  const [activeLocation, setActiveLocation] = useState(null);
  const [latestRealLifeTask, setLatestRealLifeTask] = useState('');
  const [showRealLifeNudge, setShowRealLifeNudge] = useState(false);

  const sessionStartRef = useRef(Date.now());
  const nudgedThisSessionRef = useRef(false);

  const activeSkill =
    SKILLS.find((s) => s.id === profile.selectedSkillId) || SKILLS[0];
  const coachLang = profile.coachLang || 'hi-IN';
  const isStudioCity = activeSkill.cityId === 'studio';

  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(profile));
    } catch {
      // Ignore storage issues
    }
  }, [profile]);

  useEffect(() => {
    const interval = setInterval(() => {
      if (
        !nudgedThisSessionRef.current &&
        !activeLocation &&
        profile.completedIds.length >= 1 &&
        Date.now() - sessionStartRef.current >= REAL_LIFE_MINUTES_MS
      ) {
        nudgedThisSessionRef.current = true;
        setShowRealLifeNudge(true);
      }
    }, 15000);
    return () => clearInterval(interval);
  }, [activeLocation, profile.completedIds.length]);

  useEffect(() => {
    const locs = isStudioCity ? STUDIO_LOCATIONS : JAIPUR_LOCATIONS;
    const timer = setTimeout(() => {
      locs.forEach((loc) => {
        prefetchVoice({
          text: loc.greeting,
          role: 'npc',
          languageCode: 'en-IN',
          sceneId: loc.id,
        });
      });
    }, 350);
    return () => clearTimeout(timer);
  }, [isStudioCity]);

  const handleSelectSkill = (skill) => {
    unlockVoiceAudio();
    setShowSkillPicker(false);
    if (!profile.seenGuide) {
      setShowGuide(true);
    }
    setProfile((prev) => ({ ...prev, selectedSkillId: skill.id }));
  };

  const handleFinishGuide = () => {
    setShowGuide(false);
    setProfile((prev) => ({ ...prev, seenGuide: true }));
  };

  const handleOpenLocation = useCallback((loc) => {
    unlockVoiceAudio();
    // Generate a fresh scenario seed & surprise twist on every visit
    setActiveLocation(createSessionScenario(loc));
  }, []);

  const handleCompleteLocation = useCallback((locId, taskText) => {
    if (taskText) setLatestRealLifeTask(taskText);
    setProfile((prev) => {
      const alreadyDone = prev.completedIds.includes(locId);
      return {
        ...prev,
        points: alreadyDone ? prev.points : prev.points + 1,
        completedIds: alreadyDone ? prev.completedIds : [...prev.completedIds, locId],
      };
    });
  }, []);

  const handleSavePhrase = useCallback((phrase) => {
    setProfile((prev) => {
      const exists = prev.savedPhrases.some((p) => p.english === phrase.english);
      if (exists) {
        return {
          ...prev,
          savedPhrases: prev.savedPhrases.filter((p) => p.english !== phrase.english),
        };
      }
      const card = {
        ...phrase,
        box: phrase.box || 1,
        nextReviewAt: phrase.nextReviewAt || Date.now(),
      };
      return {
        ...prev,
        savedPhrases: [card, ...prev.savedPhrases],
      };
    });
  }, []);

  const handleAutoCapturePhrase = useCallback((phrase) => {
    if (!phrase?.english) return;
    setProfile((prev) => {
      const rest = prev.savedPhrases.filter((p) => p.english !== phrase.english);
      const card = {
        ...phrase,
        box: 1,
        nextReviewAt: Date.now(),
      };
      return {
        ...prev,
        savedPhrases: [card, ...rest],
      };
    });
  }, []);

  const handleReviewLeitnerCard = useCallback((english, remembered) => {
    const dayMs = 24 * 60 * 60 * 1000;
    const intervals = [0, 1, 2, 4, 8];
    setProfile((prev) => ({
      ...prev,
      savedPhrases: prev.savedPhrases.map((p) => {
        if (p.english !== english) return p;
        const nextBox = remembered ? Math.min(4, (p.box || 1) + 1) : 1;
        const delayDays = remembered ? intervals[nextBox] : 0;
        return {
          ...p,
          box: nextBox,
          nextReviewAt: Date.now() + delayDays * dayMs,
        };
      }),
    }));
  }, []);

  const handleRemovePhrase = useCallback((english) => {
    setProfile((prev) => ({
      ...prev,
      savedPhrases: prev.savedPhrases.filter((p) => p.english !== english),
    }));
  }, []);

  const handleBackToMap = useCallback(() => {
    setActiveLocation(null);
    if (!nudgedThisSessionRef.current && profile.completedIds.length >= 2) {
      nudgedThisSessionRef.current = true;
      setTimeout(() => setShowRealLifeNudge(true), 450);
    }
  }, [profile.completedIds.length]);

  const handleResetToday = () => {
    nudgedThisSessionRef.current = false;
    sessionStartRef.current = Date.now();
    setShowRealLifeNudge(false);
    setProfile((prev) => ({ ...prev, completedIds: [] }));
  };

  return (
    <div className="app-root">
      {isStudioCity ? (
        <SkillCityStage
          completedIds={profile.completedIds}
          activeSkillId={activeSkill.id}
          onOpenLocation={handleOpenLocation}
        />
      ) : (
        <CityMapStage
          completedIds={profile.completedIds}
          onOpenLocation={handleOpenLocation}
        />
      )}

      {/* Unified Ink & Parchment Navigation Bar */}
      <header className="app-topbar">
        <div className="topbar-left">
          <div className="topbar-brand">
            <img src="/logo.svg" alt="Vartalaap" className="topbar-logo" />
            <span className="topbar-wordmark">Vartalaap</span>
          </div>

          <button
            type="button"
            className="hud-pill hud-pill--track"
            onClick={() => setShowSkillPicker(true)}
            title="Switch Skill or City"
          >
            <span className="track-dot" style={{ background: activeSkill.accent }} />
            <span>{activeSkill.title}</span>
            <ChevronDown size={14} />
          </button>
        </div>

        <div className="topbar-right">
          <label className="hud-pill hud-pill--lang" title="Choose your Native AI Coach language">
            <Languages size={14} />
            <select
              className="hud-lang-select"
              aria-label="Coach language"
              value={coachLang}
              onChange={(e) =>
                setProfile((prev) => ({ ...prev, coachLang: e.target.value }))
              }
            >
              {COACH_LANGUAGES.map((lang) => (
                <option key={lang.code} value={lang.code}>
                  {lang.name} ({lang.native})
                </option>
              ))}
            </select>
          </label>

          <button
            type="button"
            className="hud-pill hud-pill--btn"
            onClick={() => setShowSavedModal(true)}
            title="Stuck-First Leitner Box & Phrasebook"
          >
            <Bookmark size={14} />
            <span>
              {(() => {
                const due = profile.savedPhrases.filter(
                  (p) => (p.nextReviewAt || 0) <= Date.now()
                ).length;
                return due > 0 ? `${due} due` : profile.savedPhrases.length;
              })()}
            </span>
          </button>

          <div className="hud-pill hud-pill--score" title="Your speaking practice points">
            <Trophy size={14} />
            <span>
              <b>{profile.points}</b> {profile.points === 1 ? 'pt' : 'pts'}
            </span>
          </div>

          <button
            type="button"
            className="hud-pill hud-pill--icon"
            onClick={() => setShowGuide(true)}
            title="Quick Guide"
            aria-label="Open guide"
          >
            <HelpCircle size={15} />
          </button>

          {profile.completedIds.length > 0 && (
            <button
              type="button"
              className="hud-pill hud-pill--icon"
              onClick={handleResetToday}
              title="Reset today's checkmarks"
              aria-label="Reset progress"
            >
              <RotateCcw size={14} />
            </button>
          )}
        </div>
      </header>

      <div className="sarvam-powered-badge" aria-label="Powered by Sarvam AI">
        <span className="sarvam-powered-dot" />
        <span>Powered by Sarvam AI</span>
      </div>

      {showSkillPicker && <SkillPickerModal onSelectSkill={handleSelectSkill} />}

      {showGuide && (
        <AnimatedGuideOverlay
          skillLabel={activeSkill.title}
          isStudioCity={isStudioCity}
          onFinish={handleFinishGuide}
        />
      )}

      {showSavedModal && (
        <SavedPhrasesModal
          phrases={profile.savedPhrases}
          coachLang={coachLang}
          onReviewCard={handleReviewLeitnerCard}
          onRemove={handleRemovePhrase}
          onClose={() => setShowSavedModal(false)}
        />
      )}

      {activeLocation && (
        <ConversationScene
          location={activeLocation}
          coachLang={coachLang}
          savedPhrases={profile.savedPhrases}
          onSavePhrase={handleSavePhrase}
          onAutoCapturePhrase={handleAutoCapturePhrase}
          onBack={handleBackToMap}
          onComplete={handleCompleteLocation}
        />
      )}

      {showRealLifeNudge && (
        <RealLifeChallengeModal
          points={profile.points}
          completedCount={profile.completedIds.length}
          latestTask={latestRealLifeTask}
          onClose={() => setShowRealLifeNudge(false)}
          onResetToday={handleResetToday}
        />
      )}
    </div>
  );
}
