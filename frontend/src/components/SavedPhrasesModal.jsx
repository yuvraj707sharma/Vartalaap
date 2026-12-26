import { useEffect, useState } from 'react';
import {
  Bookmark,
  Check,
  Eye,
  Languages,
  MapPin,
  RotateCcw,
  Trash2,
  Volume2,
  X,
} from 'lucide-react';
import { ALL_LANGUAGES, COACH_LANGUAGES } from '../scene/locations.js';
import { playVoice, unlockVoiceAudio } from '../utils/voice.js';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');
const BOX_LABELS = {
  1: 'Box 1 · Today',
  2: 'Box 2 · 2d',
  3: 'Box 3 · 4d',
  4: 'Mastered · 8d',
};

export default function SavedPhrasesModal({
  phrases,
  coachLang = 'hi-IN',
  onReviewCard,
  onRemove,
  onClose,
}) {
  const [targetLang, setTargetLang] = useState(coachLang);
  const [translations, setTranslations] = useState({});
  const [translatingKey, setTranslatingKey] = useState('');
  const [tab, setTab] = useState('due'); // 'due' | 'all'
  const [revealedKeys, setRevealedKeys] = useState({});

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  const now = Date.now();
  const duePhrases = phrases.filter((p) => (p.nextReviewAt || 0) <= now);
  const visiblePhrases = tab === 'due' ? duePhrases : phrases;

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
      if (res.status === 429 || data?.code === 'quota_exceeded') {
        setTranslations((prev) => ({
          ...prev,
          [cacheKey]: '₹20.00 free demo quota reached',
        }));
        return;
      }
      if (data?.translatedText) {
        setTranslations((prev) => ({ ...prev, [cacheKey]: data.translatedText }));
      }
    } catch {
      // Keep original saved meaning on network failure
    } finally {
      setTranslatingKey('');
    }
  };

  const toggleReveal = (key) => {
    setRevealedKeys((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  const activeLangSpec =
    ALL_LANGUAGES.find((l) => l.code === targetLang) || COACH_LANGUAGES[0];

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="saved-title">
      <div className="modal-card saved-modal-card">
        <div className="saved-modal__head">
          <div className="tour-card__eyebrow">
            <Bookmark size={11} /> Saved phrases
          </div>
          <button type="button" className="guide-skip" onClick={onClose} aria-label="Close phrasebook">
            <X size={16} />
          </button>
        </div>

        <h2 id="saved-title">Practise what you got stuck on</h2>

        {phrases.length > 0 && (
          <>
            <div className="leitner-tabs">
              <button
                type="button"
                className={`leitner-tab ${tab === 'due' ? 'is-active' : ''}`}
                onClick={() => setTab('due')}
              >
                Due Today ({duePhrases.length})
              </button>
              <button
                type="button"
                className={`leitner-tab ${tab === 'all' ? 'is-active' : ''}`}
                onClick={() => setTab('all')}
              >
                All Saved ({phrases.length})
              </button>
            </div>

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
          </>
        )}

        {phrases.length === 0 ? (
          <p className="saved-empty">
            No recall cards yet. Whenever the AI Coach rescues you in a scene—or you tap <b>Save</b> on your Report Card—that phrase enters <b>Box 1</b> anchored to the room!
          </p>
        ) : visiblePhrases.length === 0 ? (
          <p className="saved-empty">
            All caught up for today! Every card has graduated to a later Leitner interval. Switch to <b>All Saved</b> to review anytime.
          </p>
        ) : (
          <div className="saved-list">
            {visiblePhrases.map((item) => {
              const cacheKey = `${targetLang}:${item.english}`;
              const translated = translations[cacheKey];
              const isBusy = translatingKey === cacheKey;
              const boxNum = item.box || 1;
              const isQuizHidden = tab === 'due' && !revealedKeys[item.english];

              return (
                <div key={item.english} className="saved-item saved-item--leitner">
                  <div className="saved-item__meta-row">
                    <span className={`leitner-box-pill box-${boxNum}`}>
                      {BOX_LABELS[boxNum] || BOX_LABELS[1]}
                    </span>
                    {item.sceneTitle && (
                      <span className="anchor-pill">
                        <MapPin size={11} /> {item.sceneTitle}
                        {item.memoryAnchor ? ` · ${item.memoryAnchor}` : ''}
                      </span>
                    )}
                  </div>

                  <div className="saved-item__main">
                    <div className="saved-item__text">
                      {isQuizHidden ? (
                        <button
                          type="button"
                          className="recall-mask-btn"
                          onClick={() => toggleReveal(item.english)}
                        >
                          <Eye size={13} /> Recall from meaning below — tap to reveal English
                        </button>
                      ) : (
                        <strong>{item.english}</strong>
                      )}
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

                  {onReviewCard && (
                    <div className="leitner-review-row">
                      <button
                        type="button"
                        className="leitner-btn leitner-btn--pass"
                        onClick={() => {
                          setRevealedKeys((prev) => ({ ...prev, [item.english]: false }));
                          onReviewCard(item.english, true);
                        }}
                      >
                        <Check size={13} /> Recalled (+Box)
                      </button>
                      <button
                        type="button"
                        className="leitner-btn leitner-btn--reset"
                        onClick={() => {
                          setRevealedKeys((prev) => ({ ...prev, [item.english]: true }));
                          onReviewCard(item.english, false);
                        }}
                      >
                        <RotateCcw size={13} /> Still Tough (Box 1)
                      </button>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
