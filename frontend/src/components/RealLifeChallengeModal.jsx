import { Coffee, Sun, Trophy } from 'lucide-react';

export default function RealLifeChallengeModal({ points, completedCount, onClose, onResetToday }) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="reallife-title">
      <div className="modal-card reallife-card">
        <div className="reallife-card__icon">
          <Sun size={28} />
        </div>

        <div className="tour-card__eyebrow">Daily Practice Complete</div>
        <h2 id="reallife-title">Now go try this in real life!</h2>

        <p className="reallife-card__msg">
          You finished {completedCount} {completedCount === 1 ? 'task' : 'tasks'} and earned{' '}
          <b>{points} {points === 1 ? 'point' : 'points'}</b>. Screen practice is only the warmup—real
          confidence comes when you speak outside.
        </p>

        <div className="reallife-box">
          <div className="reallife-box__title">
            <Coffee size={15} />
            <span>Your Real-World Mission Today</span>
          </div>
          <p>
            Walk into your nearest café, tea stall, or local shop today and order one thing in
            English—then come back again tomorrow!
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
            Done for Today — See You Tomorrow!
          </button>
          <button type="button" className="ghost-btn" onClick={onResetToday}>
            Practice Another Round
          </button>
        </div>
      </div>
    </div>
  );
}
