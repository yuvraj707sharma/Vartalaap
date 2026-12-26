import { useEffect } from 'react';
import { X, ArrowRight, Briefcase, Compass, MessageSquare, Mic, Sparkles } from 'lucide-react';
import { SKILLS } from '../scene/locations.js';

const ICONS = {
  english: Compass,
  public_speaking: Mic,
  debate: MessageSquare,
  networking: Briefcase,
};

export default function SkillPickerModal({ onSelectSkill, onClose }) {
  useEffect(() => {
    const onKey = (e) => e.key === 'Escape' && onClose?.();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="skill-title">
      <div className="modal-card skill-picker-card">
        {onClose && (
          <button type="button" className="picker-close" onClick={onClose} aria-label="Close">
            <X size={18} />
          </button>
        )}
        <div className="skill-picker-hero">
          <div className="skill-picker-brand">
            <img src="/vartalaap-logo.jpg" alt="Vartalaap" className="tour-card__logo" />
            <div className="skill-picker-brand__meta">
              <span className="sarvam-mini-badge">
                <Sparkles size={11} /> Powered by Sarvam AI
              </span>
              <div className="skill-picker-title-tag">Voice-First Skill Simulator</div>
            </div>
          </div>
          <h2 id="skill-title">What do you want to practise?</h2>
          <p className="skill-picker-sub">
            Speak in a real situation. If you get stuck, your coach helps in your language.
          </p>
        </div>

        <div className="skill-grid">
          {SKILLS.map((skill) => {
            const Icon = ICONS[skill.id] || Compass;
            return (
              <button
                key={skill.id}
                type="button"
                className="skill-option"
                style={{ '--accent': skill.accent }}
                onClick={() => onSelectSkill(skill)}
              >
                <div className="skill-option__icon">
                  <Icon size={19} />
                </div>
                <div className="skill-option__body">
                  <div className="skill-option__meta">
                    <span className="skill-option__city">{skill.cityLabel}</span>
                    <span className="skill-option__badge">{skill.badge}</span>
                  </div>
                  <strong>{skill.title}</strong>
                  <p>{skill.subtitle}</p>
                </div>
                <ArrowRight size={16} className="skill-option__arrow" />
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
}
