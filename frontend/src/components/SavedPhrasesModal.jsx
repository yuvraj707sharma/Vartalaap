import { useState } from 'react';
import { Bookmark, Languages, Trash2, Volume2, X } from 'lucide-react';
import { COACH_LANGUAGES } from '../scene/locations.js';
import { playVoice, unlockVoiceAudio } from '../utils/voice.js';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function SavedPhrasesModal({
  phrases,
  coachLang = 'hi-IN',
  onRemove,
  onClose,
}) {
  const [targetLang, setTargetLang] = useState(coachLang);
  const [translations, setTranslations] = useState({});
  const [translatingKey, setTranslatingKey] = useState('');

  const speak = (text, role = 'npc', languageCode = 'en-IN') => {
    unlockVoiceAudio();
    playVoice({ text, role, languageCode });
  };

  const translatePhrase = async (englishText) => {
    const cacheKey = `${targetLang}:${englishText}`;
    if (translations[cacheKey] || translatingKey === cacheKey) return;
    setTranslatingKey(cacheKey);
    try {
      const res = await fetch(`${API_BASE}/api/translate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text: englishText,
          sourceLanguageCode: 'en-IN',
          targetLanguageCode: targetLang,
          mode: 'modern-colloquial',
        }),
      });
      const data = await res.json();
      if (data?.translatedText) {
        setTranslations((prev) => ({ ...prev, [cacheKey]: data.translatedText }));
      }
    } catch {
      // Keep original saved meaning on network failure
    } finally {
      setTranslatingKey('');
    }
  };

  const activeLangSpec = COACH_LANGUAGES.find((l) => l.code === targetLang) || COACH_LANGUAGES[0];

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="saved-title">
      <div className="modal-card saved-modal-card">
        <div className="saved-modal__head">
          <div className="tour-card__eyebrow">
            <Bookmark size={11} /> My Phrasebook · Sarvam Translate
          </div>
          <button type="button" className="guide-skip" onClick={onClose} aria-label="Close phrasebook">
            <X size={16} />
          </button>
        </div>

        <h2 id="saved-title">Saved Difficult Sentences</h2>

        {phrases.length > 0 && (
          <div className="saved-translate-bar">
            <span>Translate to:</span>
            <select
              value={targetLang}
              onChange={(e) => setTargetLang(e.target.value)}
              aria-label="Translate saved phrases language"
            >
              {COACH_LANGUAGES.map((l) => (
                <option key={l.code} value={l.code}>
                  {l.name} ({l.native})
                </option>
              ))}
            </select>
          </div>
        )}

        {phrases.length === 0 ? (
          <p className="saved-empty">
            No sentences saved yet. Finish a conversation and tap <b>Save</b> on any tough sentence in your Report Card!
          </p>
        ) : (
          <div className="saved-list">
            {phrases.map((item) => {
              const cacheKey = `${targetLang}:${item.english}`;
              const translated = translations[cacheKey];
              const isBusy = translatingKey === cacheKey;

              return (
                <div key={item.english} className="saved-item">
                  <div className="saved-item__text">
                    <strong>{item.english}</strong>
                    <span>{translated || item.hindi}</span>
                    {translated && (
                      <em className="saved-item__lang">
                        {activeLangSpec.name} via Sarvam Translate
                      </em>
                    )}
                  </div>
                  <div className="saved-item__actions">
                    <button
                      type="button"
                      onClick={() => translatePhrase(item.english)}
                      title={`Translate to ${activeLangSpec.name}`}
                      disabled={isBusy}
                    >
                      <Languages size={15} />
                    </button>
                    <button
                      type="button"
                      onClick={() =>
                        speak(
                          translated || item.english,
                          translated ? 'tutor' : 'npc',
                          translated ? targetLang : 'en-IN'
                        )
                      }
                      title={translated ? `Listen in ${activeLangSpec.name}` : 'Listen in English'}
                    >
                      <Volume2 size={15} />
                    </button>
                    <button type="button" onClick={() => onRemove(item.english)} title="Remove">
                      <Trash2 size={15} />
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
