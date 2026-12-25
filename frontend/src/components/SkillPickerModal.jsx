import { ArrowRight, Briefcase, Compass, MessageSquare, Mic } from 'lucide-react';
import { SKILLS } from '../scene/locations.js';

const ICONS = {
  english: Compass,
  public_speaking: Mic,
  debate: MessageSquare,
  networking: Briefcase,
};

export default function SkillPickerModal({ onSelectSkill }) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="skill-title">
      <div className="modal-card skill-picker-card">
        <div className="tour-card__brand">
          <img src="/vartalaap-logo.jpg" alt="Vartalaap" className="tour-card__logo" />
        </div>
        <div className="tour-card__eyebrow">Choose Your Practice Track</div>
        <h2 id="skill-title">What skill do you want to learn today?</h2>
        <p className="skill-picker-sub">
          Pick a skill first — then we’ll open your city map and guide you through a live spoken task.
        </p>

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
                  <Icon size={18} />
                </div>
                <div className="skill-option__body">
                  <span className="skill-option__city">{skill.cityLabel}</span>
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
