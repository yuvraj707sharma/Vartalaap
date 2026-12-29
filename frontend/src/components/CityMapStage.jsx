import { useEffect, useRef, useState } from 'react';
import { ArrowLeft, Briefcase, Check, Coffee, MapPin, Sparkles, Trees } from 'lucide-react';
import { JAIPUR_LOCATIONS, advanceCityImageFallback, getCityMapMeta } from '../scene/locations.js';

const PIN_ICONS = {
  cafe: Coffee,
  office: Briefcase,
  park: Trees,
};

export default function CityMapStage({ city = 'Jaipur', completedIds, onOpenLocation, onBackToHub }) {
  const [tilt, setTilt] = useState({ x: 0, y: 0 });
  const [zoomTarget, setZoomTarget] = useState(null);
  const viewportRef = useRef(null);
  const cityMeta = getCityMapMeta(city);

  useEffect(() => {
    const el = viewportRef.current;
    if (!el || el.scrollWidth <= el.clientWidth) return;
    el.scrollLeft = Math.round((el.scrollWidth - el.clientWidth) * 0.44);
  }, []);

  const handleMouseMove = (e) => {
    if (window.innerWidth < 768) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const nx = (e.clientX - rect.left) / rect.width - 0.5;
    const ny = (e.clientY - rect.top) / rect.height - 0.5;
    setTilt({ x: -ny * 3.0, y: nx * 3.0 });
  };

  const handleMouseLeave = () => {
    setTilt({ x: 0, y: 0 });
  };

  const handlePlayableClick = (loc) => {
    if (zoomTarget) return;
    setZoomTarget(loc);
    setTimeout(() => {
      onOpenLocation(loc);
      setZoomTarget(null);
    }, 380);
  };

  const stageTransform = zoomTarget
    ? `perspective(1400px) scale(1.62)`
    : `perspective(1400px) rotateX(${tilt.x.toFixed(2)}deg) rotateY(${tilt.y.toFixed(2)}deg) scale(1)`;

  const spotFor = (loc) => cityMeta.hotspots?.[loc.id] || loc.hotspot;
  const origin = zoomTarget
    ? `${spotFor(zoomTarget).left} ${spotFor(zoomTarget).top}`
    : '50% 50%';

  return (
    <div className="map-screen-shell">
      <div className="map-subbar">
        {onBackToHub && (
          <button type="button" className="ghost-btn map-back-btn" onClick={onBackToHub}>
            <ArrowLeft size={15} />
            <span>All Skills</span>
          </button>
        )}
        <span className="map-subbar__hint">
          <MapPin size={13} style={{ verticalAlign: 'text-bottom', marginRight: 4 }} />
          {cityMeta.city} Map · Drag map or pick a room below
        </span>
      </div>

      <div
        ref={viewportRef}
        className="svg-map-viewport"
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
      >
        <div
          className={`svg-map-stage ${zoomTarget ? 'is-zooming' : ''}`}
          style={{
            transform: stageTransform,
            transformOrigin: origin,
          }}
        >
          <img
            key={cityMeta.slug}
            src={cityMeta.primarySrc}
            alt={`${cityMeta.city} Isometric City Map`}
            className="svg-map-artwork"
            draggable={false}
            onError={(e) => advanceCityImageFallback(e.currentTarget, cityMeta.candidates)}
          />

          {/* Replace baked-in chat icon on legacy Jaipur map only */}
          {cityMeta.slug === 'jaipur' && (
            <div className="svg-logo-patch svg-logo-patch--map" aria-hidden="true">
              <img src="/logo.svg" alt="" />
            </div>
          )}

          {/* Ambient floating birds across upper cream sky */}
          <div className="ambient-sky-layer" aria-hidden="true">
            <svg className="sky-bird sky-bird--1" viewBox="0 0 36 16" fill="none">
              <path d="M2 10 Q9 2 18 9 Q27 2 34 10" stroke="#7c7264" strokeWidth="1.6" strokeLinecap="round" />
            </svg>
            <svg className="sky-bird sky-bird--2" viewBox="0 0 36 16" fill="none">
              <path d="M2 10 Q9 3 18 9 Q27 3 34 10" stroke="#8a8072" strokeWidth="1.4" strokeLinecap="round" />
            </svg>
          </div>

          {/* Subtle steam rising over Chai & Café building on map */}
          <div className="map-steam-cluster" aria-hidden="true">
            <span className="steam-wisp steam-wisp--1" />
            <span className="steam-wisp steam-wisp--2" />
            <span className="steam-wisp steam-wisp--3" />
          </div>

          {/* Subtle fountain shimmer in City Park on map */}
          <div className="map-fountain-ripple" aria-hidden="true" />

          {/* Playable Location Hotspots: Café, IT Office, City Park */}
          {JAIPUR_LOCATIONS.map((loc) => {
            const isDone = completedIds.includes(loc.id);
            const coords = spotFor(loc);
            return (
              <button
                key={loc.id}
                type="button"
                className={`map-hotspot map-hotspot--playable ${isDone ? 'is-done' : ''}`}
                style={{
                  left: coords.left,
                  top: coords.top,
                  '--accent': isDone ? '#15803d' : loc.accent,
                }}
                onClick={() => handlePlayableClick(loc)}
                aria-label={`Enter ${loc.title}: ${loc.subtitle}`}
              >
                <span className="hotspot-pulse" />
                <span className={`hotspot-tag ${isDone ? 'is-done' : ''}`}>
                  {isDone ? (
                    <>
                      <Check size={12} />
                      <span>Done</span>
                    </>
                  ) : (
                    <>
                      <Sparkles size={11} />
                      <span>Play</span>
                    </>
                  )}
                </span>
              </button>
            );
          })}
        </div>
      </div>

      {/* Bottom Quick-Launch Scenario Dock (accessible on desktop & 390px mobile) */}
      <nav className="map-scene-dock" aria-label={`${cityMeta.city} speaking scenes`}>
        {JAIPUR_LOCATIONS.map((loc) => {
          const Icon = PIN_ICONS[loc.id] || Sparkles;
          const isDone = completedIds.includes(loc.id);
          return (
            <button
              key={loc.id}
              type="button"
              className={`dock-scene-btn ${isDone ? 'is-done' : ''}`}
              style={{ '--accent': isDone ? '#15803d' : loc.accent }}
              onClick={() => handlePlayableClick(loc)}
            >
              <span className="dock-scene-btn__icon">
                <Icon size={16} />
              </span>
              <span className="dock-scene-btn__copy">
                <strong>{loc.title}</strong>
                <small>{loc.subtitle}</small>
              </span>
              <span className={`dock-scene-btn__state ${isDone ? 'is-done' : ''}`}>
                {isDone ? <Check size={13} /> : 'Enter'}
              </span>
            </button>
          );
        })}
      </nav>
    </div>
  );
}
