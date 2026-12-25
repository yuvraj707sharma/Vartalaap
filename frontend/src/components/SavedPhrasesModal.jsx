import { Bookmark, Trash2, Volume2, X } from 'lucide-react';
import { playVoice, unlockVoiceAudio } from '../utils/voice.js';

export default function SavedPhrasesModal({ phrases, onRemove, onClose }) {
  const speak = (text) => {
    unlockVoiceAudio();
    playVoice({ text, role: 'npc', languageCode: 'en-IN' });
  };

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="saved-title">
      <div className="modal-card saved-modal-card">
        <div className="saved-modal__head">
          <div className="tour-card__eyebrow">
            <Bookmark size={11} /> My Phrasebook
          </div>
          <button type="button" className="guide-skip" onClick={onClose} aria-label="Close phrasebook">
            <X size={16} />
          </button>
        </div>

        <h2 id="saved-title">Saved Difficult Sentences</h2>

        {phrases.length === 0 ? (
          <p className="saved-empty">
            No sentences saved yet. Finish a conversation and tap <b>Save</b> on any tough sentence in your Report Card!
          </p>
        ) : (
          <div className="saved-list">
            {phrases.map((item) => (
              <div key={item.english} className="saved-item">
                <div className="saved-item__text">
                  <strong>{item.english}</strong>
                  <span>{item.hindi}</span>
                </div>
                <div className="saved-item__actions">
                  <button type="button" onClick={() => speak(item.english)} title="Listen">
                    <Volume2 size={15} />
                  </button>
                  <button type="button" onClick={() => onRemove(item.english)} title="Remove">
                    <Trash2 size={15} />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
