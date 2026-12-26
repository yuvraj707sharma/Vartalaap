import { useEffect, useState } from 'react';
import { Award, MapPin, Mic, Sparkles, X } from 'lucide-react';

const STEPS = [
  {
    title: 'Pick a place',
    body: 'Choose a place and read your task. The conversation changes each visit.',
    icon: MapPin,
    spot: 'map',
  },
  {
    title: 'Hold the mic and speak',
    body: 'Stuck? Ask for a hint. Your coach explains the line, then you say it on your own.',
    icon: Mic,
    spot: 'speak',
  },
  {
    title: 'See how you did',
    body: 'Handle one surprise to get your report card, saved phrases and 1 point.',
    icon: Award,
    spot: 'score',
  },
];

export default function AnimatedGuideOverlay({ skillLabel, isStudioCity = false, onFinish }) {
  const [stepIdx, setStepIdx] = useState(0);
  const [showSpotlight, setShowSpotlight] = useState(false);

  useEffect(() => {
    const update = () => setShowSpotlight(!isStudioCity && window.innerWidth >= 768);
    update();
    window.addEventListener('resize', update);
    return () => window.removeEventListener('resize', update);
  }, [isStudioCity]);

  const current = STEPS[stepIdx];
  const Icon = current.icon;

  const handleNext = () => {
    if (stepIdx < STEPS.length - 1) {
      setStepIdx((i) => i + 1);
    } else {
      onFinish();
    }
  };

  return (
    <div className="guide-overlay" role="dialog" aria-modal="true" aria-label="Interactive Guide">
      {showSpotlight && (
        <div className={`guide-spotlight guide-spotlight--${current.spot}`} aria-hidden="true" />
      )}

      <div className="guide-card">
        <div className="guide-card__top">
          <span className="tour-card__eyebrow">
            <Sparkles size={11} /> {skillLabel} Guide · {stepIdx + 1}/{STEPS.length}
          </span>
          <button type="button" className="guide-skip" onClick={onFinish} aria-label="Skip guide">
            <X size={15} />
          </button>
        </div>

        <div className="guide-card__content">
          <div className="guide-card__icon">
            <Icon size={20} />
          </div>
          <div>
            <h3>{current.title}</h3>
            <p>{current.body}</p>
          </div>
        </div>

        <div className="guide-card__footer">
          <div className="guide-dots">
            {STEPS.map((_, i) => (
              <span key={i} className={`guide-dot ${i === stepIdx ? 'is-active' : ''}`} />
            ))}
          </div>
          <div className="guide-actions">
            <button type="button" className="ghost-btn-sm" onClick={onFinish}>
              Skip
            </button>
            <button type="button" className="primary-cta-sm" onClick={handleNext}>
              {stepIdx < STEPS.length - 1 ? 'Next' : 'Start Speaking'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
