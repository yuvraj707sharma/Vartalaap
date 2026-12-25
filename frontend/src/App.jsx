import { useCallback, useEffect, useRef, useState } from 'react';
import { HelpCircle, RotateCcw, Trophy } from 'lucide-react';
import CityMapStage from './components/CityMapStage.jsx';
import TourGuideModal from './components/TourGuideModal.jsx';
import ConversationScene from './components/ConversationScene.jsx';
import RealLifeChallengeModal from './components/RealLifeChallengeModal.jsx';
import { LOCATIONS } from './scene/locations.js';
import './App.css';

const STORAGE_KEY = 'vartalaap_profile_v1';
const REAL_LIFE_MINUTES_MS = 12 * 60 * 1000;

function loadProfile() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) return JSON.parse(raw);
  } catch {
    // Ignore storage issues
  }
  return { points: 0, completedIds: [], seenTour: false };
}

export default function App() {
  const [profile, setProfile] = useState(loadProfile);
  const [showTour, setShowTour] = useState(() => !loadProfile().seenTour);
  const [activeLocation, setActiveLocation] = useState(null);
  const [showRealLifeNudge, setShowRealLifeNudge] = useState(false);

  const sessionStartRef = useRef(Date.now());
  const nudgedThisSessionRef = useRef(false);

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

  const handleCloseTour = () => {
    setShowTour(false);
    setProfile((prev) => ({ ...prev, seenTour: true }));
  };

  const handleOpenLocation = useCallback((loc) => {
    setActiveLocation(loc);
  }, []);

  const handleCompleteLocation = useCallback((locId) => {
    setProfile((prev) => {
      const alreadyDone = prev.completedIds.includes(locId);
      return {
        ...prev,
        points: alreadyDone ? prev.points : prev.points + 1,
        completedIds: alreadyDone ? prev.completedIds : [...prev.completedIds, locId],
      };
    });
  }, []);

  const handleBackToMap = useCallback(() => {
    setActiveLocation(null);

    if (
      !nudgedThisSessionRef.current &&
      profile.completedIds.length >= 2
    ) {
      nudgedThisSessionRef.current = true;
      setTimeout(() => setShowRealLifeNudge(true), 450);
    }
  }, [profile.completedIds.length]);

  const handleResetProgress = () => {
    nudgedThisSessionRef.current = false;
    sessionStartRef.current = Date.now();
    setShowRealLifeNudge(false);
    setProfile((prev) => ({ ...prev, completedIds: [] }));
  };

  return (
    <div className="app-root">
      <CityMapStage
        completedIds={profile.completedIds}
        onOpenLocation={handleOpenLocation}
      />

      {/* Floating Top-Center HUD (positioned cleanly away from baked SVG header & JAIPUR badge) */}
      <div className="floating-hud">
        <button type="button" className="hud-pill hud-pill--btn" onClick={() => setShowTour(true)}>
          <HelpCircle size={15} />
          <span>Guide</span>
        </button>

        <div className="hud-pill hud-pill--score" title="Your speaking practice points">
          <Trophy size={15} />
          <span>
            <b>{profile.points}</b> {profile.points === 1 ? 'pt' : 'pts'} ·{' '}
            {profile.completedIds.length}/{LOCATIONS.length} done
          </span>
        </div>

        {profile.completedIds.length > 0 && (
          <button
            type="button"
            className="hud-pill hud-pill--btn"
            onClick={handleResetProgress}
            title="Reset today's checkmarks"
            aria-label="Reset progress"
          >
            <RotateCcw size={14} />
          </button>
        )}
      </div>

      {!activeLocation && !showTour && !showRealLifeNudge && (
        <div className="map-prompt-pill">
          Click <b>Chai &amp; Café</b>, <b>IT Office</b>, or <b>City Park</b> to start speaking
        </div>
      )}

      {showTour && <TourGuideModal onClose={handleCloseTour} />}

      {activeLocation && (
        <ConversationScene
          location={activeLocation}
          onBack={handleBackToMap}
          onComplete={handleCompleteLocation}
        />
      )}

      {showRealLifeNudge && (
        <RealLifeChallengeModal
          points={profile.points}
          completedCount={profile.completedIds.length}
          onClose={() => setShowRealLifeNudge(false)}
          onResetToday={handleResetProgress}
        />
      )}
    </div>
  );
}
