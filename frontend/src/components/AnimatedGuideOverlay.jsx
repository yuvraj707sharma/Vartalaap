import { useState } from 'react';
import { Award, MapPin, Mic, Sparkles, X } from 'lucide-react';

const STEPS = [
  {
    title: '1. Choose a place & read your task',
    body: 'Tap any highlighted pin on the map (like Chai & Café or IT Office). Each visit starts a brand-new conversation.',
    icon: MapPin,
    spot: 'map',
  },
  {
    title: '2. Speak → Hint → Hindi Coach → Solo Repeat',
    body: 'Hold Mic to reply. Stuck? First you get a gentle Hint, then the Hindi Coach explains it word-by-word so you can say it again on your own — plus handle a surprise twist!',
    icon: Mic,
    spot: 'speak',
  },
  {
    title: '3. Report Card, Saved Sentences & Real-Life Task',
    body: 'Finish the scene to see your Report Card, save tough sentences, earn +1 point, and take one small real-world challenge outside.',
    icon: Award,
    spot: 'score',
  },
];

export default function AnimatedGuideOverlay({ skillLabel, onFinish }) {
  const [stepIdx, setStepIdx] = useState(0);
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
      {/* Animated spotlight ring pointing at the map or HUD */}
      <div className={`guide-spotlight guide-spotlight--${current.spot}`} aria-hidden="true" />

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
              {stepIdx < STEPS.length - 1 ? 'Next →' : 'Let’s Go!'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
