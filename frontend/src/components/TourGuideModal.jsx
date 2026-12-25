import { Compass, HelpCircle, Mic, Trophy } from 'lucide-react';

export default function TourGuideModal({ onClose }) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="tour-title">
      <div className="modal-card tour-card">
        <div className="tour-card__brand">
          <img src="/vartalaap-logo.jpg" alt="Vartalaap" className="tour-card__logo" />
        </div>
        <div className="tour-card__eyebrow">Quick Tour Guide</div>
        <h2 id="tour-title">Practice real English in 3 simple steps</h2>

        <div className="tour-steps">
          <div className="tour-step">
            <div className="tour-step__icon">
              <Compass size={18} />
            </div>
            <div>
              <strong>1. Pick a place on the Jaipur Map</strong>
              <p>Click <b>Chai &amp; Café</b>, <b>IT Office</b>, or <b>City Park</b> to enter a real conversation.</p>
            </div>
          </div>

          <div className="tour-step">
            <div className="tour-step__icon">
              <Mic size={18} />
            </div>
            <div>
              <strong>2. Speak naturally — Hindi Tutor has your back</strong>
              <p>
                Reply in English using the Mic. If you freeze or slip into Hindi, an{' '}
                <b>AI Tutor window</b> pops up to explain it word-by-word in Hindi.
              </p>
            </div>
          </div>

          <div className="tour-step">
            <div className="tour-step__icon">
              <Trophy size={18} />
            </div>
            <div>
              <strong>3. Earn points &amp; try it in real life</strong>
              <p>
                Get <b>+1 point</b> for each place you finish. After 1–2 short tasks, head outside
                and speak English at a real café or shop!
              </p>
            </div>
          </div>
        </div>

        <button type="button" className="primary-cta" onClick={onClose}>
          Start Practicing
        </button>

        <div className="tour-footnote">
          <HelpCircle size={13} />
          <span>You can reopen this guide anytime from the top bar.</span>
        </div>
      </div>
    </div>
  );
}
