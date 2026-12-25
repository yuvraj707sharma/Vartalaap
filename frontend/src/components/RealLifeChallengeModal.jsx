import { Coffee, Sun, Trophy } from 'lucide-react';

export default function RealLifeChallengeModal({
  points,
  completedCount,
  latestTask,
  onClose,
  onResetToday,
}) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="reallife-title">
      <div className="modal-card reallife-card">
        <div className="reallife-card__icon">
          <Sun size={28} />
        </div>

        <div className="tour-card__eyebrow">Daily Practice Complete</div>
        <h2 id="reallife-title">Now go try this in real life!</h2>

        <p className="reallife-card__msg">
          You finished <b>{completedCount}</b> {completedCount === 1 ? 'scene' : 'scenes'} and
          earned <b>{points} {points === 1 ? 'point' : 'points'}</b>. Close the app now and try
          speaking outside for real!
        </p>

        <div className="reallife-box">
          <div className="reallife-box__title">
            <Coffee size={15} />
            <span>Your Real-Life Task Today</span>
          </div>
          <p>
            {latestTask ||
              'Walk into your nearest café, tea stall, or shop today and order or ask for something in English — then come back tomorrow!'}
          </p>
        </div>

        <div className="reallife-stats">
          <div>
            <Trophy size={16} />
            <span>Total Profile Points: <b>{points}</b></span>
          </div>
        </div>

        <div className="reallife-actions">
          <button type="button" className="primary-cta" onClick={onClose}>
            Got It — See You Tomorrow!
          </button>
          <button type="button" className="ghost-btn" onClick={onResetToday}>
            Practice Another Scene
          </button>
        </div>
      </div>
    </div>
  );
}
