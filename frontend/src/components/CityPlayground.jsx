import { useCallback, useEffect, useState } from 'react';
import {
  Crown,
  Flame,
  Globe,
  MapPin,
  Plus,
  RefreshCw,
  ShieldAlert,
  Sparkles,
  Users,
  X,
} from 'lucide-react';
import { ALL_LANGUAGES, POPULAR_CITIES, findLanguage, getRankInfo } from '../scene/locations';
import {
  createCityBubble,
  ensureGuestSession,
  fetchCityBubbles,
  fetchCityPresence,
  fetchTownhallLeaderboard,
} from '../utils/playgroundClient';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function CityPlayground({ profile, onJoinBubble, onUpdateProfile }) {
  const [selectedCity, setSelectedCity] = useState(profile?.city || 'Jaipur');
  const [presence, setPresence] = useState({
    city: profile?.city || 'Jaipur',
    onlineCount: 2,
    offlineCount: 6,
    peakHourLabel: '8:00 PM IST',
    onlineUsers: [],
  });
  const [bubbles, setBubbles] = useState([]);
  const [leaders, setLeaders] = useState([]);
  const [leaderScope, setLeaderScope] = useState('city');
  const [loading, setLoading] = useState(false);

  // Create Glowing Bubble modal
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [newTopic, setNewTopic] = useState('');
  const [newTargetLang, setNewTargetLang] = useState(profile?.targetLang || 'en-IN');
  const [newFlagWordsText, setNewFlagWordsText] = useState('matlab, umm, stupid');
  const [newMaxStrikes, setNewMaxStrikes] = useState(2);
  const [newAiPeers, setNewAiPeers] = useState(true);
  const [creating, setCreating] = useState(false);

  const cityList = Array.from(new Set([profile?.city || 'Jaipur', ...POPULAR_CITIES]));

  const loadPlaygroundData = useCallback(async () => {
    setLoading(true);
    try {
      await ensureGuestSession(API_BASE, { ...profile, city: selectedCity });
      const [presData, bubbleList, lbData] = await Promise.all([
        fetchCityPresence(API_BASE, selectedCity),
        fetchCityBubbles(API_BASE, selectedCity, profile?.targetLang || 'en-IN'),
        fetchTownhallLeaderboard(API_BASE, selectedCity, leaderScope, profile),
      ]);
      if (presData) setPresence(presData);
      if (Array.isArray(bubbleList)) setBubbles(bubbleList);
      if (Array.isArray(lbData?.leaders)) setLeaders(lbData.leaders);
    } finally {
      setLoading(false);
    }
  }, [leaderScope, profile, selectedCity]);

  useEffect(() => {
    loadPlaygroundData();
  }, [loadPlaygroundData]);

  const handleCityChange = (city) => {
    setSelectedCity(city);
    onUpdateProfile?.({ city });
  };

  const handleCreateBubble = async (e) => {
    e.preventDefault();
    if (!newTopic.trim() || creating) return;
    setCreating(true);
    try {
      const flagWords = newFlagWordsText
        .split(',')
        .map((w) => w.trim().toLowerCase())
        .filter(Boolean);
      const created = await createCityBubble(API_BASE, {
        city: selectedCity,
        topic: newTopic.trim(),
        hostName: profile?.name || 'Host',
        targetLang: newTargetLang,
        flagWords,
        maxStrikes: Number(newMaxStrikes),
        aiPeersEnabled: newAiPeers,
      });
      setShowCreateModal(false);
      setNewTopic('');
      setBubbles((prev) => [created, ...prev]);
      onJoinBubble(created);
    } finally {
      setCreating(false);
    }
  };

  return (
    <section className="playground-view" aria-label="City Playground and Townhall">
      {/* City Header & Live Presence Bar */}
      <header className="playground-header">
        <div className="playground-header__title">
          <span className="eyebrow">
            <Sparkles size={12} /> City Playground &amp; Live GD Bubbles
          </span>
          <h1>{selectedCity} Speaking Grounds</h1>
          <div className="presence-pill" aria-label="City online presence">
            <span className="presence-dot" />
            <span>
              <strong>{selectedCity}</strong> · {presence.onlineCount} Online · {presence.offlineCount} Offline · Peak ~
              {presence.peakHourLabel}
            </span>
          </div>
        </div>

        <div className="playground-header__actions">
          <label className="city-select-wrap" aria-label="Switch city">
            <MapPin size={14} />
            <select
              value={selectedCity}
              onChange={(e) => handleCityChange(e.target.value)}
              className="city-select-input"
            >
              {cityList.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </label>

          <button
            type="button"
            className="ghost-btn"
            onClick={loadPlaygroundData}
            disabled={loading}
            aria-label="Refresh city playground"
          >
            <RefreshCw size={15} className={loading ? 'spin-icon' : ''} />
            <span>Refresh</span>
          </button>

          <button
            type="button"
            className="primary-btn"
            onClick={() => setShowCreateModal(true)}
          >
            <Plus size={16} />
            <span>Create Bubble</span>
          </button>
        </div>
      </header>

      <div className="playground-grid">
        {/* Glowing GD Bubbles */}
        <div className="playground-bubbles-col">
          <div className="section-head-row">
            <h2>Glowing GD Rooms ({bubbles.length})</h2>
            <small>Live AI roommates ready anytime</small>
          </div>

          <div className="glow-bubbles-grid">
            {bubbles.length === 0 ? (
              <div className="playground-empty-card">
                <h3>No live GD bubbles in {selectedCity} yet</h3>
                <p>
                  Only real user-created rooms appear here — start the first live room in{' '}
                  <strong>{selectedCity}</strong> with custom Flag Words and optional AI Roommates!
                </p>
                <div className="playground-empty-actions">
                  <button
                    type="button"
                    className="primary-btn"
                    onClick={() => setShowCreateModal(true)}
                  >
                    <Plus size={15} />
                    <span>Start First {selectedCity} Room</span>
                  </button>
                  <button
                    type="button"
                    className="ghost-btn"
                    onClick={() => {
                      setNewTopic('Placement GD: Work From Office vs Remote for freshers');
                      setShowCreateModal(true);
                    }}
                  >
                    Use Starter Topic
                  </button>
                </div>
              </div>
            ) : (
              bubbles.map((bubble) => {
                const langObj = findLanguage(bubble.targetLang, 'en-IN');
                return (
                  <article key={bubble.id} className="glow-bubble-card">
                    <div className="glow-bubble-card__top">
                      <span className="bubble-live-pill">
                        <Flame size={12} /> Live Room
                      </span>
                      <span className="bubble-lang-chip">{langObj.short}</span>
                    </div>

                    <h3>{bubble.topic}</h3>
                    <p className="glow-bubble-card__host">
                      Hosted by <strong>{bubble.hostName}</strong> ·{' '}
                      <Users size={13} style={{ verticalAlign: 'text-bottom' }} /> {bubble.activeSpeakers || 1} active
                    </p>

                    {bubble.flagWords?.length > 0 && (
                      <div className="flag-guard-pill">
                        <ShieldAlert size={13} />
                        <span>
                          Host Flag Guard ({bubble.maxStrikes} {bubble.maxStrikes === 1 ? 'Strike Kick' : 'Strikes'}):{' '}
                          {bubble.flagWords.slice(0, 4).join(', ')}
                        </span>
                      </div>
                    )}

                    <button
                      type="button"
                      className="primary-btn glow-bubble-card__join"
                      onClick={() => onJoinBubble(bubble)}
                    >
                      Join &amp; Speak →
                    </button>
                  </article>
                );
              })
            )}
          </div>
        </div>

        {/* City Townhall Hall of Fame */}
        <aside className="townhall-card" aria-label="Townhall Hall of Fame">
          <div className="townhall-card__head">
            <div>
              <span className="eyebrow">
                <Crown size={12} /> Hall of Fame
              </span>
              <h2>{leaderScope === 'city' ? `${selectedCity} Townhall` : 'Global Townhall'}</h2>
            </div>

            <div className="scope-toggle" role="tablist" aria-label="Leaderboard scope">
              <button
                type="button"
                role="tab"
                aria-selected={leaderScope === 'city'}
                className={`scope-btn ${leaderScope === 'city' ? 'is-active' : ''}`}
                onClick={() => setLeaderScope('city')}
              >
                <MapPin size={12} /> {selectedCity}
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={leaderScope === 'global'}
                className={`scope-btn ${leaderScope === 'global' ? 'is-active' : ''}`}
                onClick={() => setLeaderScope('global')}
              >
                <Globe size={12} /> Global
              </button>
            </div>
          </div>

          {leaders.length === 0 ? (
            <p className="townhall-empty-note">
              No Townhall points recorded in {selectedCity} yet — join or create a bubble to claim #1!
            </p>
          ) : (
            <ol className="townhall-list">
              {leaders.map((leader, idx) => {
                const rankInfo = getRankInfo(leader.xp || leader.gdPoints || 0);
                const isYou =
                  leader.isSelf ||
                  (profile?.name && leader.name.toLowerCase() === profile.name.toLowerCase() && leader.city === selectedCity);
                return (
                  <li key={leader.guestId || leader.id || idx} className={`townhall-row ${isYou ? 'is-self' : ''}`}>
                    <span className="townhall-rank">{idx === 0 ? '👑' : `#${idx + 1}`}</span>
                    <div className="townhall-who">
                      <strong>
                        {leader.name} {isYou ? '(You)' : ''}
                      </strong>
                      <small>
                        {rankInfo.current.badge} {rankInfo.current.name} · {leader.city}
                      </small>
                    </div>
                    <span className="townhall-pts">{leader.gdPoints} GD pts</span>
                  </li>
                );
              })}
            </ol>
          )}
        </aside>
      </div>

      {/* Create Glowing Bubble Modal */}
      {showCreateModal && (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-label="Create Glowing GD Bubble">
          <div className="modal-card bubble-modal">
            <div className="modal-head">
              <div>
                <span className="eyebrow">Host a Live Room</span>
                <h2>Create Glowing Bubble in {selectedCity}</h2>
              </div>
              <button
                type="button"
                className="icon-close-btn"
                onClick={() => setShowCreateModal(false)}
                aria-label="Close modal"
              >
                <X size={18} />
              </button>
            </div>

            <form onSubmit={handleCreateBubble} className="bubble-form">
              <label className="field-label" htmlFor="bubble-topic-input">
                Discussion Topic
              </label>
              <input
                id="bubble-topic-input"
                type="text"
                className="v-input"
                placeholder="e.g. Should college grades matter for tech hiring?"
                value={newTopic}
                onChange={(e) => setNewTopic(e.target.value)}
                required
                autoFocus
              />

              <label className="field-label" htmlFor="bubble-lang-select">
                Target Speaking Language
              </label>
              <select
                id="bubble-lang-select"
                className="v-input"
                value={newTargetLang}
                onChange={(e) => setNewTargetLang(e.target.value)}
              >
                {ALL_LANGUAGES.map((l) => (
                  <option key={l.code} value={l.code}>
                    {l.name} ({l.native})
                  </option>
                ))}
              </select>

              <label className="field-label" htmlFor="bubble-flag-words">
                Host Flag Words (comma-separated — AI Judge enforces immediately)
              </label>
              <input
                id="bubble-flag-words"
                type="text"
                className="v-input"
                placeholder="e.g. matlab, umm, stupid"
                value={newFlagWordsText}
                onChange={(e) => setNewFlagWordsText(e.target.value)}
              />

              <div className="bubble-policy-row">
                <div>
                  <span className="field-label">Kick Policy</span>
                  <div className="kick-policy-pills">
                    {[1, 2].map((s) => (
                      <button
                        key={s}
                        type="button"
                        className={`city-chip ${newMaxStrikes === s ? 'is-selected' : ''}`}
                        onClick={() => setNewMaxStrikes(s)}
                      >
                        {s === 1 ? '1 Strike = Instant Kick' : '2 Strikes'}
                      </button>
                    ))}
                  </div>
                </div>

                <label className="ai-peers-toggle">
                  <input
                    type="checkbox"
                    checked={newAiPeers}
                    onChange={(e) => setNewAiPeers(e.target.checked)}
                  />
                  <span>Allow AI Roommates</span>
                </label>
              </div>

              <div className="bubble-form-actions">
                <button type="button" className="ghost-btn" onClick={() => setShowCreateModal(false)}>
                  Cancel
                </button>
                <button type="submit" className="primary-btn" disabled={creating || !newTopic.trim()}>
                  {creating ? 'Launching...' : 'Launch Glowing Bubble →'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </section>
  );
}
