import { useState } from 'react';
import { ALL_LANGUAGES, POPULAR_CITIES, findLanguage } from '../scene/locations';

export default function OnboardingFlow({ initialProfile, onComplete }) {
  const [step, setStep] = useState(1);
  const [name, setName] = useState(initialProfile?.name || '');
  const [city, setCity] = useState(initialProfile?.city || 'Jaipur');
  const [customCity, setCustomCity] = useState('');
  const [nativeLang, setNativeLang] = useState(initialProfile?.nativeLang || 'hi-IN');
  const [targetLang, setTargetLang] = useState(initialProfile?.targetLang || 'en-IN');

  const nativeObj = findLanguage(nativeLang, 'hi-IN');
  const targetObj = findLanguage(targetLang, 'en-IN');
  const resolvedCity = (customCity.trim() || city || 'Jaipur').slice(0, 32);

  const handleNext = (e) => {
    e?.preventDefault();
    if (step === 1) {
      setStep(2);
      return;
    }
    if (step === 2) {
      // Pick sensible non-identical target default if native == target
      if (nativeLang === targetLang) {
        setTargetLang(nativeLang === 'en-IN' ? 'hi-IN' : 'en-IN');
      }
      setStep(3);
      return;
    }
    onComplete({
      name: name.trim() || 'Learner',
      city: resolvedCity,
      nativeLang,
      targetLang,
      onboarded: true,
    });
  };

  return (
    <div className="onboarding-screen">
      <div className="onboarding-card">
        <div className="onboarding-brand">
          <img src="/logo.svg" alt="Vartalaap logo" className="onboarding-logo" />
          <span className="onboarding-brand-text">Vartalaap Skill Gym</span>
        </div>

        <div className="onboarding-stepper" aria-label={`Step ${step} of 3`}>
          {[1, 2, 3].map((idx) => (
            <span
              key={idx}
              className={`onboarding-step-dot ${step === idx ? 'is-active' : ''} ${step > idx ? 'is-done' : ''}`}
            />
          ))}
        </div>

        {step === 1 && (
          <form className="onboarding-step-body" onSubmit={handleNext}>
            <span className="eyebrow">Step 1 of 3 · Welcome</span>
            <h1>First, what should your coach call you?</h1>
            <p className="onboarding-sub">
              Practice speaking under real pressure, debate bold opinions, or learn any tricky concept in your own mother tongue.
            </p>
            <label className="field-label" htmlFor="onboarding-name">
              Your name
            </label>
            <input
              id="onboarding-name"
              type="text"
              className="v-input"
              placeholder="e.g. Aarav, Priya, Yuvraj..."
              value={name}
              onChange={(e) => setName(e.target.value)}
              maxLength={32}
              autoFocus
            />
            <label className="field-label" htmlFor="onboarding-custom-city" style={{ marginTop: '14px' }}>
              Your City or State (powers your City Map &amp; Townhall)
            </label>
            <div className="city-chip-grid" role="radiogroup" aria-label="Select your city">
              {POPULAR_CITIES.map((c) => {
                const active = !customCity.trim() && city === c;
                return (
                  <button
                    key={c}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    className={`city-chip ${active ? 'is-selected' : ''}`}
                    onClick={() => {
                      setCity(c);
                      setCustomCity('');
                    }}
                  >
                    {c}
                  </button>
                );
              })}
            </div>
            <input
              id="onboarding-custom-city"
              type="text"
              className="v-input"
              placeholder="Or type another city (e.g. Indore, Surat)..."
              value={customCity}
              onChange={(e) => setCustomCity(e.target.value)}
              maxLength={32}
              style={{ marginTop: '8px' }}
            />
            <div className="onboarding-actions">
              <button type="submit" className="primary-btn onboarding-next-btn">
                Continue ({resolvedCity}) →
              </button>
            </div>
          </form>
        )}

        {step === 2 && (
          <div className="onboarding-step-body">
            <span className="eyebrow">Step 2 of 3 · Comfort Language</span>
            <h1>Which language feels like home to you, {name.trim() || 'friend'}?</h1>
            <p className="onboarding-sub">
              When you freeze mid-sentence, your AI Coach rescues you in this language — and our Desi ELI5 Buddy teaches here too.
            </p>
            <div className="lang-grid" role="radiogroup" aria-label="Select your mother tongue">
              {ALL_LANGUAGES.map((lang) => {
                const active = nativeLang === lang.code;
                return (
                  <button
                    key={lang.code}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    className={`lang-tile ${active ? 'is-selected' : ''}`}
                    onClick={() => setNativeLang(lang.code)}
                  >
                    <span className="lang-tile__native">{lang.native}</span>
                    <span className="lang-tile__name">{lang.name}</span>
                  </button>
                );
              })}
            </div>
            <div className="onboarding-actions">
              <button type="button" className="ghost-btn" onClick={() => setStep(1)}>
                ← Back
              </button>
              <button type="button" className="primary-btn onboarding-next-btn" onClick={handleNext}>
                Continue ({nativeObj.short}) →
              </button>
            </div>
          </div>
        )}

        {step === 3 && (
          <div className="onboarding-step-body">
            <span className="eyebrow">Step 3 of 3 · Target Practice Language</span>
            <h1>Which language do you want to speak fluently?</h1>
            <p className="onboarding-sub">
              Your Situations, Debates, and Public Speaking Q&amp;A will run in{' '}
              <strong>{targetObj.name}</strong>, backed by <strong>{nativeObj.name}</strong> rescue coaching.
            </p>
            <div className="lang-grid" role="radiogroup" aria-label="Select target speaking language">
              {ALL_LANGUAGES.map((lang) => {
                const active = targetLang === lang.code;
                return (
                  <button
                    key={lang.code}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    className={`lang-tile ${active ? 'is-selected' : ''}`}
                    onClick={() => setTargetLang(lang.code)}
                  >
                    <span className="lang-tile__native">{lang.native}</span>
                    <span className="lang-tile__name">{lang.name}</span>
                  </button>
                );
              })}
            </div>
            <div className="onboarding-actions">
              <button type="button" className="ghost-btn" onClick={() => setStep(2)}>
                ← Back
              </button>
              <button type="button" className="primary-btn onboarding-next-btn" onClick={handleNext}>
                Enter Vartalaap ({nativeObj.short} → {targetObj.short})
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
