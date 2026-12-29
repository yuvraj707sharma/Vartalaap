import { useCallback, useEffect, useRef, useState } from 'react';
import {
  Bookmark,
  Compass,
  HelpCircle,
  Home,
  RotateCcw,
  Trophy,
  User,
  Users,
} from 'lucide-react';
import OnboardingFlow from './components/OnboardingFlow.jsx';
import SkillHub, { ProfilePanel } from './components/SkillHub.jsx';
import TopicPickerModal from './components/TopicPickerModal.jsx';
import CityMapStage from './components/CityMapStage.jsx';
import CityPlayground from './components/CityPlayground.jsx';
import GDBubbleRoom from './components/GDBubbleRoom.jsx';
import AnimatedGuideOverlay from './components/AnimatedGuideOverlay.jsx';
import ConversationScene from './components/ConversationScene.jsx';
import SavedPhrasesModal from './components/SavedPhrasesModal.jsx';
import RealLifeChallengeModal from './components/RealLifeChallengeModal.jsx';
import {
  JAIPUR_LOCATIONS,
  buildLangPathScenario,
  createSessionScenario,
  findLanguage,
} from './scene/locations.js';
import { prefetchVoice, unlockVoiceAudio } from './utils/voice.js';
import './App.css';

const STORAGE_KEY = 'vartalaap_profile_v3';
const LEGACY_STORAGE_KEY = 'vartalaap_profile_v2';
const REAL_LIFE_MINUTES_MS = 12 * 60 * 1000;

function loadProfile() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      return {
        name: parsed.name || '',
        city: parsed.city || 'Jaipur',
        nativeLang: parsed.nativeLang || parsed.coachLang || 'hi-IN',
        targetLang: parsed.targetLang || 'en-IN',
        coachLang: parsed.nativeLang || parsed.coachLang || 'hi-IN',
        onboarded: Boolean(parsed.onboarded),
        points: parsed.points || 0,
        xp: parsed.xp ?? (parsed.points || 0) * 25,
        gdPoints: parsed.gdPoints || 0,
        sceneStars: parsed.sceneStars || {},
        accountEmail: parsed.accountEmail || '',
        completedIds: Array.isArray(parsed.completedIds) ? parsed.completedIds : [],
        savedPhrases: Array.isArray(parsed.savedPhrases) ? parsed.savedPhrases : [],
        seenGuide: Boolean(parsed.seenGuide),
        clonedVoiceId: parsed.clonedVoiceId || '',
        useVoiceClone: Boolean(parsed.useVoiceClone),
      };
    }
    const legacyRaw = localStorage.getItem(LEGACY_STORAGE_KEY);
    if (legacyRaw) {
      const legacy = JSON.parse(legacyRaw);
      return {
        name: legacy.name || '',
        nativeLang: legacy.nativeLang || legacy.coachLang || 'hi-IN',
        targetLang: legacy.targetLang || 'en-IN',
        coachLang: legacy.nativeLang || legacy.coachLang || 'hi-IN',
        onboarded: false, // Ensure V1 upgraders see the new 3-step onboarding once while keeping points & phrases
        points: legacy.points || 0,
        completedIds: Array.isArray(legacy.completedIds) ? legacy.completedIds : [],
        savedPhrases: Array.isArray(legacy.savedPhrases) ? legacy.savedPhrases : [],
        seenGuide: Boolean(legacy.seenGuide),
        clonedVoiceId: '',
        useVoiceClone: false,
      };
    }
  } catch {
    // Ignore storage issues
  }
  return {
    name: '',
    city: 'Jaipur',
    nativeLang: 'hi-IN',
    targetLang: 'en-IN',
    coachLang: 'hi-IN',
    onboarded: false,
    points: 0,
    xp: 0,
    gdPoints: 0,
    sceneStars: {},
    accountEmail: '',
    completedIds: [],
    savedPhrases: [],
    seenGuide: false,
    clonedVoiceId: '',
    useVoiceClone: false,
  };
}

export default function App() {
  const [profile, setProfile] = useState(loadProfile);
  const [activeView, setActiveView] = useState('hub'); // 'hub' | 'jaipur' | 'playground' | 'profile'
  const [activeBubble, setActiveBubble] = useState(null);
  const [topicModule, setTopicModule] = useState(null);
  const [showGuide, setShowGuide] = useState(false);
  const [showSavedModal, setShowSavedModal] = useState(false);
  const [activeLocation, setActiveLocation] = useState(null);
  const [latestRealLifeTask, setLatestRealLifeTask] = useState('');
  const [showRealLifeNudge, setShowRealLifeNudge] = useState(false);

  const sessionStartRef = useRef(Date.now());
  const nudgedThisSessionRef = useRef(false);

  const nativeLang = profile.nativeLang || profile.coachLang || 'hi-IN';
  const targetLang = profile.targetLang || 'en-IN';
  const nativeSpec = findLanguage(nativeLang, 'hi-IN');
  const targetSpec = findLanguage(targetLang, 'en-IN');

  const dueCount = profile.savedPhrases.filter(
    (p) => (p.nextReviewAt || 0) <= Date.now()
  ).length;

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
        !activeBubble &&
        !showSavedModal &&
        !topicModule &&
        !showGuide &&
        profile.completedIds.length >= 1 &&
        Date.now() - sessionStartRef.current >= REAL_LIFE_MINUTES_MS
      ) {
        nudgedThisSessionRef.current = true;
        setShowRealLifeNudge(true);
      }
    }, 15000);
    return () => clearInterval(interval);
  }, [activeBubble, activeLocation, profile.completedIds.length, showGuide, showSavedModal, topicModule]);

  useEffect(() => {
    if (!profile.onboarded || activeView !== 'jaipur') return undefined;
    const timer = setTimeout(() => {
      JAIPUR_LOCATIONS.forEach((loc) => {
        const scenario = createSessionScenario(loc, targetLang, null, profile?.name || '', profile?.city || 'Jaipur');
        const firstLine = scenario.greeting;
        if (firstLine) {
          prefetchVoice({
            text: firstLine,
            role: 'npc',
            languageCode: targetLang,
            targetLang,
            nativeLang,
            sceneId: loc.id,
          });
        }
      });
    }, 350);
    return () => clearTimeout(timer);
  }, [profile.onboarded, activeView, targetLang, nativeLang, profile?.name, profile?.city]);

  const handleCompleteOnboarding = (data) => {
    unlockVoiceAudio();
    setProfile((prev) => ({
      ...prev,
      name: data.name,
      city: data.city || prev.city || 'Jaipur',
      nativeLang: data.nativeLang,
      targetLang: data.targetLang,
      coachLang: data.nativeLang,
      onboarded: true,
    }));
  };

  const handleUpdateProfile = (patch) => {
    setProfile((prev) => ({ ...prev, ...patch }));
  };

  const handleOpenJaipur = () => {
    unlockVoiceAudio();
    setActiveView('jaipur');
    if (!profile.seenGuide) {
      setShowGuide(true);
    }
  };

  const handleFinishGuide = () => {
    setShowGuide(false);
    setProfile((prev) => ({ ...prev, seenGuide: true }));
  };

  const handleOpenLocation = useCallback(
    (loc, brief = null) => {
      unlockVoiceAudio();
      setActiveLocation(createSessionScenario(loc, targetLang, brief, profile?.name || '', profile?.city || 'Jaipur'));
    },
    [targetLang, profile?.name, profile?.city]
  );

  const handleLaunchTopicBrief = (mod, brief) => {
    setTopicModule(null);
    handleOpenLocation(mod, brief);
  };

  const handleCompleteLocation = useCallback((locId, taskText, earnedXp = 25, stars = 1) => {
    if (taskText) setLatestRealLifeTask(taskText);
    setProfile((prev) => {
      const alreadyDone = prev.completedIds.includes(locId);
      const prevStars = Number(prev.sceneStars?.[locId] || 0);
      return {
        ...prev,
        points: alreadyDone ? prev.points : prev.points + 1,
        xp: (prev.xp || 0) + Number(earnedXp || 25),
        sceneStars: {
          ...(prev.sceneStars || {}),
          [locId]: Math.max(prevStars, Number(stars || 1)),
        },
        completedIds: alreadyDone ? prev.completedIds : [...prev.completedIds, locId],
      };
    });
  }, []);

  const handleAwardPlaygroundPoints = useCallback((deltaGd = 0, deltaXp = 0) => {
    setProfile((prev) => ({
      ...prev,
      gdPoints: (prev.gdPoints || 0) + Number(deltaGd || 0),
      xp: (prev.xp || 0) + Number(deltaXp || 0),
    }));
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

  const handleBackToShell = useCallback(() => {
    setActiveLocation(null);
    if (
      !nudgedThisSessionRef.current &&
      !activeBubble &&
      !showSavedModal &&
      !topicModule &&
      !showGuide &&
      profile.completedIds.length >= 2
    ) {
      nudgedThisSessionRef.current = true;
      setTimeout(() => setShowRealLifeNudge(true), 450);
    }
  }, [activeBubble, profile.completedIds.length, showGuide, showSavedModal, topicModule]);

  const handleResetToday = () => {
    nudgedThisSessionRef.current = false;
    sessionStartRef.current = Date.now();
    setShowRealLifeNudge(false);
    setProfile((prev) => ({ ...prev, completedIds: [] }));
  };

  if (!profile.onboarded) {
    return (
      <OnboardingFlow
        initialProfile={profile}
        onComplete={handleCompleteOnboarding}
      />
    );
  }

  return (
    <div className="app-shell">
      {/* Desktop Sidebar Rail (>= 960px) */}
      <aside className="desktop-sidebar" aria-label="Main navigation">
        <div className="desktop-sidebar__brand">
          <img src="/logo.svg" alt="Vartalaap" className="brand-logo" />
          <div className="brand-copy">
            <strong>Vartalaap</strong>
            <span>Real-World Skill Gym</span>
          </div>
        </div>

        <nav className="desktop-sidebar__nav">
          <button
            type="button"
            className={`rail-nav-btn ${activeView === 'hub' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('hub');
            }}
          >
            <Home size={18} />
            <span>Home Hub</span>
          </button>

          <button
            type="button"
            className={`rail-nav-btn ${activeView === 'jaipur' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              handleOpenJaipur();
            }}
          >
            <Compass size={18} />
            <span>{profile?.city || 'Jaipur'} Map</span>
          </button>

          <button
            type="button"
            className={`rail-nav-btn ${activeView === 'playground' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('playground');
            }}
          >
            <Users size={18} />
            <span>City Playground</span>
          </button>

          <button
            type="button"
            className={`rail-nav-btn ${showSavedModal ? 'is-active' : ''}`}
            onClick={() => setShowSavedModal(true)}
          >
            <Bookmark size={18} />
            <span>Saved Phrases</span>
            {dueCount > 0 && <span className="rail-badge">{dueCount}</span>}
          </button>

          <button
            type="button"
            className={`rail-nav-btn ${activeView === 'profile' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('profile');
            }}
          >
            <User size={18} />
            <span>Profile</span>
          </button>
        </nav>

        <div className="desktop-sidebar__foot">
          <div className="sidebar-lang-card">
            <small>Active Languages</small>
            <strong>
              {nativeSpec.short} → {targetSpec.short}
            </strong>
          </div>
          <div className="sidebar-points-pill">
            <Trophy size={15} />
            <span>
              <b>{profile.points}</b> {profile.points === 1 ? 'pt' : 'pts'}
            </span>
          </div>
        </div>
      </aside>

      {/* Main Content Area */}
      <div className="app-workspace">
        {/* Compact Single-Row Top Bar (Mobile primary / clean utility bar on desktop) */}
        <header className="topbar">
          <div className="topbar__left">
            <img src="/logo.svg" alt="Vartalaap" className="brand-logo topbar__mobile-logo" />
            <div className="brand-copy topbar__mobile-brand">
              <strong>Vartalaap</strong>
            </div>
          </div>

          <div className="topbar__right">
            <button
              type="button"
              className="hud-pill hud-pill--btn"
              onClick={() => setActiveView('profile')}
              title="Change mother tongue or practice language"
            >
              <span>
                {nativeSpec.short} → {targetSpec.short}
              </span>
            </button>

            <button
              type="button"
              className="hud-pill hud-pill--btn topbar-due-btn"
              onClick={() => setShowSavedModal(true)}
              title="Saved Phrases & Daily Review"
            >
              <Bookmark size={14} />
              <span>{dueCount > 0 ? `${dueCount} due` : profile.savedPhrases.length}</span>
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
              aria-label="Open quick guide"
              title="Quick Guide"
            >
              <HelpCircle size={15} />
            </button>

            {profile.completedIds.length > 0 && (
              <button
                type="button"
                className="hud-pill hud-pill--icon"
                onClick={handleResetToday}
                aria-label="Reset progress"
                title="Reset today's checkmarks"
              >
                <RotateCcw size={14} />
              </button>
            )}
          </div>
        </header>

        <main className="main-stage-scroll">
          {activeView === 'hub' && (
            <SkillHub
              profile={profile}
              onOpenJaipur={handleOpenJaipur}
              onOpenPlayground={() => setActiveView('playground')}
              onSelectTopicModule={(mod) => setTopicModule(mod)}
              onStartLangLevel={(lvl) => {
                const { loc, brief } = buildLangPathScenario(lvl, profile);
                handleOpenLocation(loc, brief);
              }}
              onSavePhrase={handleSavePhrase}
              onAwardXp={(pts) => handleAwardPlaygroundPoints(0, pts)}
              onOpenProfile={() => setActiveView('profile')}
              onOpenLeitner={() => setShowSavedModal(true)}
              dueReviewCount={dueCount}
            />
          )}

          {activeView === 'playground' && (
            <CityPlayground
              profile={profile}
              onJoinBubble={(b) => {
                unlockVoiceAudio();
                setActiveBubble(b);
              }}
              onUpdateProfile={handleUpdateProfile}
            />
          )}

          {activeView === 'jaipur' && (
            <CityMapStage
              city={profile?.city || 'Jaipur'}
              completedIds={profile.completedIds}
              onOpenLocation={handleOpenLocation}
              onBackToHub={() => setActiveView('hub')}
            />
          )}

          {activeView === 'profile' && (
            <ProfilePanel
              profile={profile}
              onUpdateProfile={handleUpdateProfile}
              onResetOnboarding={() => handleUpdateProfile({ onboarded: false })}
            />
          )}
        </main>

        {/* Mobile Fixed Bottom Thumb-Zone Bar (< 960px) */}
        <nav className="mobile-bottom-nav" aria-label="Bottom navigation">
          <button
            type="button"
            className={`bottom-nav-btn ${activeView === 'hub' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('hub');
            }}
          >
            <Home size={18} />
            <span>Home</span>
          </button>

          <button
            type="button"
            className={`bottom-nav-btn ${activeView === 'playground' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('playground');
            }}
          >
            <Users size={18} />
            <span>Playground</span>
          </button>

          <button
            type="button"
            className={`bottom-nav-btn ${showSavedModal ? 'is-active' : ''}`}
            onClick={() => setShowSavedModal(true)}
          >
            <Bookmark size={18} />
            <span>Saved{dueCount > 0 ? ` (${dueCount})` : ''}</span>
          </button>

          <button
            type="button"
            className={`bottom-nav-btn ${activeView === 'profile' && !showSavedModal ? 'is-active' : ''}`}
            onClick={() => {
              setShowSavedModal(false);
              setActiveView('profile');
            }}
          >
            <User size={18} />
            <span>Profile</span>
          </button>
        </nav>
      </div>

      {topicModule && (
        <TopicPickerModal
          module={topicModule}
          profile={profile}
          onClose={() => setTopicModule(null)}
          onLaunch={handleLaunchTopicBrief}
        />
      )}

      {showGuide && (
        <AnimatedGuideOverlay
          skillLabel={`Everyday Situations & ${profile?.city || 'Jaipur'} Map`}
          isStudioCity={false}
          onFinish={handleFinishGuide}
        />
      )}

      {showSavedModal && (
        <SavedPhrasesModal
          phrases={profile.savedPhrases}
          coachLang={nativeLang}
          onReviewCard={handleReviewLeitnerCard}
          onRemove={handleRemovePhrase}
          onClose={() => setShowSavedModal(false)}
        />
      )}

      {activeLocation && (
        <ConversationScene
          location={activeLocation}
          profile={profile}
          coachLang={nativeLang}
          nativeLang={nativeLang}
          targetLang={targetLang}
          savedPhrases={profile.savedPhrases}
          onSavePhrase={handleSavePhrase}
          onAutoCapturePhrase={handleAutoCapturePhrase}
          onBack={handleBackToShell}
          onComplete={handleCompleteLocation}
        />
      )}

      {activeBubble && (
        <GDBubbleRoom
          bubble={activeBubble}
          profile={profile}
          onAwardPoints={handleAwardPlaygroundPoints}
          onBack={() => setActiveBubble(null)}
        />
      )}

      {showRealLifeNudge && (
        <RealLifeChallengeModal
          points={profile.points}
          completedCount={profile.completedIds.length}
          latestTask={latestRealLifeTask}
          onClose={() => setShowRealLifeNudge(false)}
          onResetToday={() => setShowRealLifeNudge(false)}
        />
      )}
    </div>
  );
}
