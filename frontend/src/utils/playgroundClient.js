// Zero-config City Playground, Presence & Townhall client powered by the Go backend
// with seamless localStorage fallback so no external database or login wall is ever required.

const GUEST_ID_KEY = 'vartalaap_guest_id_v1';
const LOCAL_BUBBLES_KEY = 'vartalaap_local_bubbles_v1';
const LOCAL_TURNS_KEY = 'vartalaap_local_turns_v1';

export function getOrCreateGuestId() {
  if (typeof window === 'undefined') return 'guest-local';
  try {
    let id = window.localStorage.getItem(GUEST_ID_KEY);
    if (!id) {
      id = `guest-${Math.random().toString(36).slice(2, 10)}`;
      window.localStorage.setItem(GUEST_ID_KEY, id);
    }
    return id;
  } catch {
    return 'guest-local';
  }
}

export function getCurrentISTHour() {
  try {
    const now = new Date();
    const utcMinutes = now.getUTCHours() * 60 + now.getUTCMinutes();
    const istMinutes = (utcMinutes + 330) % (24 * 60);
    return Math.floor(istMinutes / 60);
  } catch {
    return 20;
  }
}

function readLocalJson(key, fallback) {
  try {
    const raw = window.localStorage.getItem(key);
    return raw ? JSON.parse(raw) : fallback;
  } catch {
    return fallback;
  }
}

function writeLocalJson(key, val) {
  try {
    window.localStorage.setItem(key, JSON.stringify(val));
  } catch {
    // ignore quota errors
  }
}

export function buildSeededCityBubbles(city = 'Jaipur', targetLang = 'en-IN') {
  const safeCity = city || 'Jaipur';
  return [
    {
      id: `seed-${safeCity.toLowerCase().replace(/[^a-z0-9]/g, '')}-chai`,
      city: safeCity,
      topic: `${safeCity} Chai Tapri: Should AI replace junior coding interviews?`,
      hostName: 'Rohan (AI Host)',
      targetLang,
      flagWords: ['matlab', 'stupid', 'shut up'],
      maxStrikes: 2,
      aiPeersEnabled: true,
      activeSpeakers: 3,
      isSeeded: true,
      createdAt: Date.now() - 180000,
    },
    {
      id: `seed-${safeCity.toLowerCase().replace(/[^a-z0-9]/g, '')}-gd`,
      city: safeCity,
      topic: 'Placement GD: Work From Office vs Remote for freshers',
      hostName: 'Kavya (AI Host)',
      targetLang,
      flagWords: ['yaar', 'bakwas', 'idiot'],
      maxStrikes: 1,
      aiPeersEnabled: true,
      activeSpeakers: 4,
      isSeeded: true,
      createdAt: Date.now() - 90000,
    },
  ];
}

export async function ensureGuestSession(apiBase = '', profile = {}) {
  const guestId = getOrCreateGuestId();
  const payload = {
    guestId,
    name: profile.name || 'Learner',
    city: profile.city || 'Jaipur',
    nativeLang: profile.nativeLang || 'hi-IN',
    targetLang: profile.targetLang || 'en-IN',
    usualHour: getCurrentISTHour(),
    gdPoints: Number(profile.gdPoints || 0),
    xp: Number(profile.xp || 0),
    accountEmail: profile.accountEmail || '',
  };
  try {
    const res = await fetch(`${apiBase}/api/playground/presence`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (res.ok) return await res.json();
  } catch {
    // local fallback
  }
  return { ok: true, guestId, fallback: true };
}

export async function claimLocalAccount(apiBase = '', profile = {}, email = '') {
  const cleanEmail = email.trim().toLowerCase();
  if (!cleanEmail || !cleanEmail.includes('@')) {
    throw new Error('Please enter a valid email address.');
  }
  const guestId = getOrCreateGuestId();
  try {
    const res = await fetch(`${apiBase}/api/playground/presence`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        guestId,
        name: profile.name || 'Learner',
        city: profile.city || 'Jaipur',
        nativeLang: profile.nativeLang || 'hi-IN',
        targetLang: profile.targetLang || 'en-IN',
        usualHour: getCurrentISTHour(),
        gdPoints: Number(profile.gdPoints || 0),
        xp: Number(profile.xp || 0),
        accountEmail: cleanEmail,
      }),
    });
    if (res.ok) {
      return { email: cleanEmail, guestId };
    }
  } catch {
    // local fallback
  }
  return { email: cleanEmail, guestId, fallback: true };
}

export async function fetchCityPresence(apiBase = '', city = 'Jaipur') {
  try {
    const res = await fetch(`${apiBase}/api/playground/presence?city=${encodeURIComponent(city)}`);
    if (res.ok) return await res.json();
  } catch {
    // local fallback
  }
  return {
    city,
    onlineCount: 2,
    offlineCount: 9,
    peakHourLabel: '8:30 PM IST',
    onlineUsers: [
      { name: 'Rohan', usualHour: 20 },
      { name: 'Kavya', usualHour: 21 },
    ],
  };
}

export async function fetchTownhallLeaderboard(apiBase = '', city = 'Jaipur', scope = 'city', localProfile = null) {
  try {
    const res = await fetch(
      `${apiBase}/api/playground/leaderboard?city=${encodeURIComponent(city)}&scope=${encodeURIComponent(scope)}`
    );
    if (res.ok) {
      const data = await res.json();
      if (Array.isArray(data.leaders)) return data;
    }
  } catch {
    // local fallback
  }
  const guestId = getOrCreateGuestId();
  const base = [
    { id: 'seed-1', name: 'Kavya Sharma', city, gdPoints: 245, xp: 410 },
    { id: 'seed-2', name: 'Rohan Verma', city, gdPoints: 190, xp: 320 },
    { id: 'seed-3', name: 'Ananya Nair', city: 'Bengaluru', gdPoints: 165, xp: 290 },
    { id: 'seed-4', name: 'Kabir Mehta', city: 'Mumbai', gdPoints: 120, xp: 210 },
  ];
  if (localProfile) {
    base.push({
      id: guestId,
      name: localProfile.name || 'You',
      city: localProfile.city || city,
      gdPoints: Number(localProfile.gdPoints || 0),
      xp: Number(localProfile.xp || 0),
      isSelf: true,
    });
  }
  const filtered = scope === 'global' ? base : base.filter((b) => b.city.toLowerCase() === city.toLowerCase() || b.isSelf);
  filtered.sort((a, b) => b.gdPoints - a.gdPoints);
  return { city, scope, leaders: filtered.slice(0, 10) };
}

export async function fetchCityBubbles(apiBase = '', city = 'Jaipur', targetLang = 'en-IN') {
  try {
    const res = await fetch(
      `${apiBase}/api/playground/bubbles?city=${encodeURIComponent(city)}&targetLang=${encodeURIComponent(targetLang)}`
    );
    if (res.ok) {
      const data = await res.json();
      if (Array.isArray(data.bubbles) && data.bubbles.length > 0) return data.bubbles;
    }
  } catch {
    // local fallback
  }
  const local = readLocalJson(LOCAL_BUBBLES_KEY, []).filter(
    (b) => !city || b.city.toLowerCase() === city.toLowerCase()
  );
  return local.length > 0 ? [...local, ...buildSeededCityBubbles(city, targetLang)] : buildSeededCityBubbles(city, targetLang);
}

export async function createCityBubble(apiBase = '', bubbleInput) {
  const guestId = getOrCreateGuestId();
  const payload = {
    ...bubbleInput,
    hostId: guestId,
  };
  try {
    const res = await fetch(`${apiBase}/api/playground/bubbles`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (res.ok) {
      const data = await res.json();
      if (data.bubble) return data.bubble;
    }
  } catch {
    // local fallback
  }
  const created = {
    id: `bubble-${Date.now()}`,
    city: payload.city || 'Jaipur',
    topic: payload.topic,
    hostName: payload.hostName || 'You',
    hostId: guestId,
    targetLang: payload.targetLang || 'en-IN',
    flagWords: payload.flagWords || [],
    maxStrikes: Number(payload.maxStrikes || 2),
    aiPeersEnabled: payload.aiPeersEnabled !== false,
    activeSpeakers: 1,
    createdAt: Date.now(),
  };
  const existing = readLocalJson(LOCAL_BUBBLES_KEY, []);
  writeLocalJson(LOCAL_BUBBLES_KEY, [created, ...existing].slice(0, 20));
  return created;
}

export async function fetchBubbleTurns(apiBase = '', bubbleId) {
  if (!bubbleId) return { turns: [], scores: {} };
  try {
    const res = await fetch(`${apiBase}/api/playground/bubbles/turns?bubbleId=${encodeURIComponent(bubbleId)}`);
    if (res.ok) return await res.json();
  } catch {
    // local fallback
  }
  const all = readLocalJson(LOCAL_TURNS_KEY, {});
  return all[bubbleId] || { turns: [], scores: {} };
}

export async function postBubbleTurnRecord(apiBase = '', bubbleId, entry) {
  if (!bubbleId) return;
  try {
    await fetch(`${apiBase}/api/playground/bubbles/turns`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ bubbleId, ...entry }),
    });
    return;
  } catch {
    // local fallback
  }
  const all = readLocalJson(LOCAL_TURNS_KEY, {});
  const cur = all[bubbleId] || { turns: [], scores: {} };
  cur.turns = [...cur.turns, entry].slice(-40);
  if (entry.speaker && entry.pointsAwarded) {
    cur.scores[entry.speaker] = (cur.scores[entry.speaker] || 0) + Number(entry.pointsAwarded);
  }
  all[bubbleId] = cur;
  writeLocalJson(LOCAL_TURNS_KEY, all);
}

export async function recordTownhallScore(apiBase = '', profile, deltaGdPoints, deltaXp) {
  const guestId = getOrCreateGuestId();
  try {
    await fetch(`${apiBase}/api/playground/presence`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        guestId,
        name: profile.name || 'Learner',
        city: profile.city || 'Jaipur',
        nativeLang: profile.nativeLang || 'hi-IN',
        targetLang: profile.targetLang || 'en-IN',
        usualHour: getCurrentISTHour(),
        gdPoints: Number(profile.gdPoints || 0) + Number(deltaGdPoints || 0),
        xp: Number(profile.xp || 0) + Number(deltaXp || 0),
        accountEmail: profile.accountEmail || '',
      }),
    });
  } catch {
    // ignore offline fallback
  }
}
