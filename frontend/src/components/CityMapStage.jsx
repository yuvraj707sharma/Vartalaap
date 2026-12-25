import { useEffect, useRef, useState } from 'react';
import { Check, Sparkles } from 'lucide-react';
import { JAIPUR_LOCATIONS, PREVIEW_PINS } from '../scene/locations.js';

export default function CityMapStage({ completedIds, onOpenLocation }) {
  const [tilt, setTilt] = useState({ x: 0, y: 0 });
  const [zoomTarget, setZoomTarget] = useState(null);
  const [toast, setToast] = useState(null);
  const viewportRef = useRef(null);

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
    setTilt({ x: -ny * 3.2, y: nx * 3.2 });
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
    }, 420);
  };

  const handlePreviewClick = (pin) => {
    setToast(`${pin.title} — Coming soon! Try Chai & Café, IT Office, or City Park.`);
    setTimeout(() => {
      setToast((curr) => (curr?.startsWith(pin.title) ? null : curr));
    }, 2600);
  };

  const stageTransform = zoomTarget
    ? `perspective(1400px) scale(1.62)`
    : `perspective(1400px) rotateX(${tilt.x.toFixed(2)}deg) rotateY(${tilt.y.toFixed(2)}deg) scale(1)`;

  const origin = zoomTarget
    ? `${zoomTarget.hotspot.left} ${zoomTarget.hotspot.top}`
    : '50% 50%';

  return (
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
          src="/scenes/city-map.svg"
          alt="Jaipur Isometric City Map"
          className="svg-map-artwork"
          draggable={false}
        />

        {/* Replace baked-in chat icon with the Vartalaap logo */}
        <div className="svg-logo-patch svg-logo-patch--map" aria-hidden="true">
          <img src="/logo.svg" alt="" />
        </div>

        {/* Ambient floating clouds / birds across upper cream sky */}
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

        {/* Playable Location Hotspots: Chai & Café, IT Office, City Park */}
        {JAIPUR_LOCATIONS.map((loc) => {
          const isDone = completedIds.includes(loc.id);
          return (
            <button
              key={loc.id}
              type="button"
              className={`map-hotspot map-hotspot--playable ${isDone ? 'is-done' : ''}`}
              style={{
                left: loc.hotspot.left,
                top: loc.hotspot.top,
                '--accent': isDone ? '#16a34a' : loc.accent,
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

        {/* Non-playable preview pins for coming-soon feedback */}
        {PREVIEW_PINS.map((pin) => (
          <button
            key={pin.id}
            type="button"
            className="map-hotspot map-hotspot--preview"
            style={{ left: pin.left, top: pin.top }}
            onClick={() => handlePreviewClick(pin)}
            aria-label={pin.title}
          />
        ))}
      </div>

      {toast && (
        <div className="map-toast" role="status">
          {toast}
        </div>
      )}
    </div>
  );
}
