import { Check, MessageSquare, Mic, Sparkles, Users } from 'lucide-react';
import { STUDIO_LOCATIONS } from '../scene/locations.js';

const STUDIO_ICONS = {
  public_speaking: Mic,
  debate: MessageSquare,
  networking: Users,
};

export default function SkillCityStage({ completedIds, activeSkillId, onOpenLocation }) {
  return (
    <div className="studio-viewport">
      <div className="studio-header-copy">
        <div className="tour-card__eyebrow">Bengaluru · Communication Skill Studio</div>
        <h2>Pick a Live Speaking Arena</h2>
        <p>Every session throws a fresh curveball so you build real spontaneous confidence.</p>
      </div>

      <div className="studio-cards">
        {STUDIO_LOCATIONS.map((loc) => {
          const Icon = STUDIO_ICONS[loc.id] || Sparkles;
          const isDone = completedIds.includes(loc.id);
          const isFocused = activeSkillId === loc.id;
          return (
            <button
              key={loc.id}
              type="button"
              className={`studio-card ${isFocused ? 'is-focused' : ''} ${isDone ? 'is-done' : ''}`}
              style={{ '--accent': isDone ? '#16a34a' : loc.accent }}
              onClick={() => onOpenLocation(loc)}
            >
              <div className="studio-card__top">
                <div className="studio-card__icon">
                  <Icon size={22} />
                </div>
                {isDone ? (
                  <span className="done-badge">
                    <Check size={12} /> Done
                  </span>
                ) : (
                  <span className="play-badge">
                    <Sparkles size={12} /> {isFocused ? 'Recommended' : 'Practice'}
                  </span>
                )}
              </div>

              <h3>{loc.title}</h3>
              <span className="studio-card__sub">{loc.subtitle}</span>
              <p className="studio-card__goal">{loc.goal}</p>

              <div className="studio-card__cta">Enter Arena →</div>
            </button>
          );
        })}
      </div>
    </div>
  );
}
