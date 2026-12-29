export const ALL_LANGUAGES = [
  { code: 'en-IN', name: 'English', native: 'English', short: 'EN' },
  { code: 'hi-IN', name: 'Hindi', native: 'हिन्दी', short: 'HI' },
  { code: 'bn-IN', name: 'Bengali', native: 'বাংলা', short: 'BN' },
  { code: 'ta-IN', name: 'Tamil', native: 'தமிழ்', short: 'TA' },
  { code: 'te-IN', name: 'Telugu', native: 'తెలుగు', short: 'TE' },
  { code: 'mr-IN', name: 'Marathi', native: 'मराठी', short: 'MR' },
  { code: 'gu-IN', name: 'Gujarati', native: 'ગુજરાતી', short: 'GU' },
  { code: 'kn-IN', name: 'Kannada', native: 'ಕನ್ನಡ', short: 'KN' },
  { code: 'ml-IN', name: 'Malayalam', native: 'മലയാളം', short: 'ML' },
  { code: 'pa-IN', name: 'Punjabi', native: 'ਪੰਜਾਬੀ', short: 'PA' },
  { code: 'od-IN', name: 'Odia', native: 'ଓଡ଼ିଆ', short: 'OD' },
];

export const COACH_LANGUAGES = ALL_LANGUAGES.filter((l) => l.code !== 'en-IN');

export function findLanguage(code, fallback = 'en-IN') {
  return ALL_LANGUAGES.find((l) => l.code === code) || ALL_LANGUAGES.find((l) => l.code === fallback) || ALL_LANGUAGES[0];
}

export const JAIPUR_LOCATIONS = [
  {
    id: 'cafe',
    cityId: 'jaipur',
    title: 'Chai & Café',
    subtitle: 'Order & Handle Twists',
    npcName: 'Barista',
    greetings: [
      'Hello! Welcome to Chai & Café. What can I get started for you today?',
      'Hey there! Good to see you at Chai & Café. What would you like to order?',
      'Welcome to Chai & Café! Ready whenever you are — what would you like to have?',
    ],
    twists: [
      'Our cold coffee blender just stopped working—would an iced Americano or masala chai work instead?',
      'We just ran out of regular milk—only almond or oat milk is left.',
      'Our card machine is down right now—is UPI or cash fine with you?',
    ],
    goal: 'Order a drink politely and adapt to a sudden surprise',
    memoryAnchor: 'Espresso Counter',
    sceneSvg: '/scenes/cafe-scene.webp',
    aspectRatio: '16 / 9',
    accent: '#d95d39',
    hotspot: { left: '31.1%', top: '44.5%' },
  },
  {
    id: 'office',
    cityId: 'jaipur',
    title: 'IT Office',
    subtitle: 'Interview & Pushback',
    npcName: 'Interviewer',
    greetings: [
      'Hello! Please have a seat. Could you introduce yourself and walk me through your main project?',
      'Hi, welcome! Let us start simple — tell me a little about yourself and something you built recently.',
    ],
    twists: [
      'Why would someone pick your solution instead of a regular chatbot?',
      'Suppose you only had 48 hours to fix one weakness in your work—what changes first?',
    ],
    goal: 'Introduce yourself cleanly and defend your work under follow-ups',
    memoryAnchor: 'Interview Whiteboard',
    sceneSvg: '/scenes/office-scene.webp',
    aspectRatio: '16 / 9',
    accent: '#2563eb',
    hotspot: { left: '53.0%', top: '17.5%' },
  },
  {
    id: 'park',
    cityId: 'jaipur',
    title: 'City Park',
    subtitle: 'Ask Directions Outdoors',
    npcName: 'Park Local',
    greetings: [
      'Hello! You look like you are searching for somewhere. Do you need directions?',
      'Hi there! Nice afternoon in the park — are you trying to find a place nearby?',
    ],
    twists: [
      'The east park gate is closed for repairs today—take the shaded side lane past the fountain.',
      'Walk past the fountain and tell me if you want the quick market shortcut or quiet road.',
    ],
    goal: 'Ask clearly for directions and verify an alternate route',
    memoryAnchor: 'Central Fountain',
    sceneSvg: '/scenes/park-scene.webp',
    aspectRatio: '4 / 3',
    accent: '#15803d',
    hotspot: { left: '64.4%', top: '43.2%' },
  },
];

export const TOPIC_MODULES = [
  {
    id: 'public_speaking',
    cityId: 'studio',
    title: 'Public Speaking Stage',
    subtitle: 'Live Auditorium & Q&A',
    description: 'Step onto a live stage on any topic you pick, hear crowd ambience, and handle pointed audience Q&A.',
    badge: 'Stage + Q&A',
    npcName: 'Stage Host',
    memoryAnchor: 'Auditorium Mic',
    accent: '#7c3aed',
    suggestions: [
      'Why mother-tongue thinking helps you speak faster',
      'How AI is transforming Tier-2 & Tier-3 classrooms in India',
      'One daily habit every student should change',
    ],
    goal: 'Deliver a crisp talk and handle live audience Q&A',
  },
  {
    id: 'debate',
    cityId: 'studio',
    title: 'Live Debate Arena',
    subtitle: 'Multi-Voice Pushback',
    description: 'Face strong male and female debaters backed by live news context while Prism tracks consistency.',
    badge: 'Dual Voices',
    npcName: 'Ananya · Moderator',
    memoryAnchor: 'Debate Lectern',
    accent: '#d95d39',
    suggestions: [
      'Should AI tutors replace traditional homework?',
      'Remote work helps freshers or slows mentorship?',
      'Are college degrees losing value in tech hiring?',
    ],
    goal: 'Defend your stance across multi-turn counter-arguments',
  },
  {
    id: 'learn_skill',
    cityId: 'studio',
    title: 'Learn Any New Skill',
    subtitle: 'Desi Kid-to-Kid ELI5 Buddy',
    description: 'Understand any tricky topic in your mother tongue via funny Aloo Paratha, Chai Tapri & Gully Cricket analogies.',
    badge: 'Desi ELI5',
    npcName: 'Golu · Kid Tutor',
    memoryAnchor: 'Chai Tapri Board',
    accent: '#0d9488',
    suggestions: [
      'How UPI payments work behind the scenes',
      'How APIs and JSON talk to each other',
      'Why compound interest beats keeping cash idle',
    ],
    goal: 'Explore a concept through intuitive desi analogies and check questions',
  },
];

export const LOCATIONS = [...JAIPUR_LOCATIONS, ...TOPIC_MODULES];

const LOCALIZED_GREETING_PREFIX = {
  'hi-IN': 'नमस्ते! तैयार हैं? आइए अपनी बातचीत शुरू करते हैं:',
  'bn-IN': 'নমস্কার! চলুন শুরু করা যাক:',
  'ta-IN': 'வணக்கம்! தொடங்கலாமா?',
  'te-IN': 'నమస్కారం! మనం మొదలుపెడదామా?',
  'mr-IN': 'नमस्कार! चला सुरुवात करूया:',
  'gu-IN': 'નમસ્તે! ચાલો શરૂ કરીએ:',
  'kn-IN': 'ನಮಸ್ಕಾರ! ಬನ್ನಿ ಪ್ರಾರಂಭಿಸೋಣ:',
  'ml-IN': 'നമസ്കാരം! നമുക്ക് തുടങ്ങാം:',
  'pa-IN': 'ਸਤ ਸ੍ਰੀ ਅਕਾਲ! ਆਓ ਸ਼ੁਰੂ ਕਰੀਏ:',
  'od-IN': 'ନମସ୍କାର! ଆସନ୍ତୁ ଆରମ୍ଭ କରିବା:',
};

const CITY_LOCAL_FLAVOR = {
  jaipur: { cafe: 'Jaipur Chai & Café', park: 'Central Park Jaipur', office: 'Jaipur IT Park' },
  chennai: { cafe: 'Pondy Bazaar Chai & Café', park: 'Anna Nagar Park', office: 'OMR Tech Corridor' },
  bengaluru: { cafe: 'Indiranagar Chai & Café', park: 'Cubbon Park', office: 'Bengaluru Tech Park' },
  'delhi-ncr': { cafe: 'Chandni Chowk Chai & Café', park: 'India Gate Lawns', office: 'Connaught Place Hub' },
  delhi: { cafe: 'Chandni Chowk Chai & Café', park: 'India Gate Lawns', office: 'Connaught Place Hub' },
  mumbai: { cafe: 'Corner Café & Chai Tapri', park: 'Central Park Stage', office: 'Tech Office Plaza' },
  pune: { cafe: 'FC Road Cafés', park: 'Koregaon Park', office: 'Hinjawadi Tech Park' },
  hyderabad: { cafe: 'Irani Chai Corner', park: 'Hussain Sagar Tank Bund', office: 'Hi-Tech City' },
  kolkata: { cafe: 'Park Street Café', park: 'Maidan Lawns', office: 'College Street Hub' },
  ahmedabad: { cafe: 'Manek Chowk Chai & Café', park: 'Kankaria Lake Park', office: 'Ashram Road Hub' },
  lucknow: { cafe: 'Hazratganj Chai & Café', park: 'Gomti Riverfront Park', office: 'Lucknow Metro Hub' },
};

const DEFAULT_HOTSPOTS = {
  cafe: { left: '58.0%', top: '77.6%' },
  office: { left: '81.6%', top: '14.5%' },
  park: { left: '25.5%', top: '75.5%' },
};

const CITY_HOTSPOTS = {
  jaipur: {
    cafe: { left: '31.1%', top: '44.5%' },
    office: { left: '53.0%', top: '17.5%' },
    park: { left: '64.4%', top: '43.2%' },
  },
  chennai: {
    cafe: { left: '50.4%', top: '41.0%' },
    office: { left: '66.0%', top: '13.4%' },
    park: { left: '13.1%', top: '83.5%' },
  },
  bengaluru: {
    cafe: { left: '56.0%', top: '54.0%' },
    office: { left: '72.0%', top: '22.0%' },
    park: { left: '43.0%', top: '42.0%' },
  },
  ahmedabad: {
    cafe: { left: '85.3%', top: '23.4%' },
    office: { left: '67.6%', top: '50.0%' },
    park: { left: '84.1%', top: '72.0%' },
  },
  kolkata: {
    cafe: { left: '59.1%', top: '16.5%' },
    office: { left: '73.5%', top: '34.3%' },
    park: { left: '42.8%', top: '59.5%' },
  },
  lucknow: {
    cafe: { left: '26.7%', top: '42.1%' },
    office: { left: '69.3%', top: '83.2%' },
    park: { left: '59.8%', top: '24.6%' },
  },
  pune: {
    cafe: { left: '31.5%', top: '24.7%' },
    office: { left: '89.3%', top: '36.9%' },
    park: { left: '83.8%', top: '67.1%' },
  },
};

export const CITY_MAP_FILES = {
  jaipur: '/scenes/city-map.webp',
  chennai: '/scenes/chennai-map.webp',
  bengaluru: '/scenes/bengaluru-map.webp',
  bangalore: '/scenes/bengaluru-map.webp',
  ahmedabad: '/scenes/ahmedabad-map.webp',
  kolkata: '/scenes/kolkata-map.webp',
  lucknow: '/scenes/lucknow-map.webp',
  pune: '/scenes/pune-map.webp',
};

export function getCityMapMeta(cityInput = 'Jaipur') {
  const city = (cityInput || 'Jaipur').trim() || 'Jaipur';
  const slug = city.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'jaipur';
  const fallbackSrc = '/scenes/common-map.webp';
  const primarySrc = CITY_MAP_FILES[slug] || fallbackSrc;
  const candidates = primarySrc === fallbackSrc ? [fallbackSrc] : [primarySrc, '/scenes/common-map.webp', '/scenes/city-map.webp'];
  const flavor = CITY_LOCAL_FLAVOR[slug] || {
    cafe: `${city} Chai & Café`,
    park: `${city} City Park`,
    office: `${city} IT Office`,
  };
  const hotspots = CITY_HOTSPOTS[slug] || DEFAULT_HOTSPOTS;
  return {
    city,
    slug,
    primarySrc: candidates[0],
    candidates,
    fallbackSrc,
    flavor,
    hotspots,
  };
}

export function advanceCityImageFallback(imgEl, candidates = ['/scenes/city-map.webp']) {
  if (!imgEl || !Array.isArray(candidates) || candidates.length === 0) return;
  const idx = Number(imgEl.dataset.fallbackIdx || '0') + 1;
  if (idx < candidates.length) {
    imgEl.dataset.fallbackIdx = String(idx);
    imgEl.src = candidates[idx];
  }
}

export function createSessionScenario(loc, targetLang = 'en-IN', brief = null, userName = '', userCity = 'Jaipur') {
  const seed = Date.now() + Math.floor(Math.random() * 10000);
  const meta = getCityMapMeta(userCity);
  const greetingsPool = loc.greetings || ['Hello! Ready whenever you are — let us begin!'];
  const twistsPool = loc.twists || ['Interesting point — can you give a real-life example?'];

  const cleanName = (userName || '').trim();
  let greeting = brief?.openingLine || greetingsPool[seed % greetingsPool.length];
  if (!brief && targetLang === 'en-IN') {
    if (loc.id === 'cafe' && meta.city) {
      greeting = greeting.replace(/Chai & Café/g, meta.flavor.cafe);
    }
    if (cleanName) {
      greeting = greeting
        .replace(/^Hello sir!/i, `Hello ${cleanName}!`)
        .replace(/^Hello!/i, `Hello ${cleanName}!`)
        .replace(/^Hi there!/i, `Hi ${cleanName}!`)
        .replace(/^Hi, welcome!/i, `Hi ${cleanName}, welcome!`);
    }
  }
  if (!brief && targetLang && targetLang !== 'en-IN' && LOCALIZED_GREETING_PREFIX[targetLang]) {
    const namePrefix = cleanName ? `${cleanName}, ` : '';
    greeting = `${LOCALIZED_GREETING_PREFIX[targetLang]} ${namePrefix}${loc.title} (${meta.city}) — ${loc.goal}`;
  }

  return {
    ...loc,
    city: meta.city,
    sessionSeed: seed,
    greeting,
    openingPanel: brief?.openingPanel || [],
    starterQuiz: brief?.starterQuiz || null,
    thumbnailUrl: brief?.thumbnailUrl || '',
    visualFlow: brief?.visualFlow || null,
    twistPrompt: twistsPool[seed % twistsPool.length],
    goal: brief?.goal || loc.goal,
    customTopic: brief?.topic || '',
    liveContext: brief?.liveContext || '',
    liveBullets: brief?.bullets || [],
    suggestedHook: brief?.suggestedHook || '',
    initialSpeakerName: brief?.speakerName || loc.npcName,
    initialSpeakerGender: brief?.speakerGender || (loc.id === 'office' || loc.id === 'park' ? 'male' : 'female'),
    initialSpeakerRole: brief?.speakerRole || 'npc',
  };
}

export const POPULAR_CITIES = [
  'Jaipur',
  'Bengaluru',
  'Delhi NCR',
  'Mumbai',
  'Pune',
  'Hyderabad',
  'Chennai',
  'Kolkata',
  'Ahmedabad',
  'Lucknow',
];

export const RANK_TIERS = [
  { id: 'observer', name: 'Quiet Observer', minXp: 0, badge: '🌱' },
  { id: 'chai_talker', name: 'Chai-Tapri Talker', minXp: 60, badge: '☕' },
  { id: 'negotiator', name: 'Smooth Negotiator', minXp: 180, badge: '🤝' },
  { id: 'commander', name: 'Stage Commander', minXp: 350, badge: '🎙️' },
  { id: 'townhall_lead', name: 'Townhall Lead', minXp: 600, badge: '👑' },
];

export function getRankInfo(xpInput = 0) {
  const xp = Math.max(0, Number(xpInput) || 0);
  let current = RANK_TIERS[0];
  let next = RANK_TIERS[1] || null;
  for (let i = 0; i < RANK_TIERS.length; i += 1) {
    if (xp >= RANK_TIERS[i].minXp) {
      current = RANK_TIERS[i];
      next = RANK_TIERS[i + 1] || null;
    }
  }
  const prevMin = current.minXp;
  const nextMin = next ? next.minXp : prevMin + 200;
  const span = Math.max(1, nextMin - prevMin);
  const progressPct = next ? Math.min(100, Math.round(((xp - prevMin) / span) * 100)) : 100;
  return {
    xp,
    current,
    next,
    xpToNext: next ? Math.max(0, nextMin - xp) : 0,
    progressPct,
  };
}

export const LANGUAGE_CURRICULUM = [
  {
    id: 'basic',
    step: 1,
    badge: 'Level 1 · Basic',
    title: 'Zero-Base Survival',
    subtitle: 'Tea stall, auto-rickshaw & polite requests',
    goal: 'Learn 3 survival phrases from scratch and speak them inside a real tea-stall scene',
  },
  {
    id: 'intermediate',
    step: 2,
    badge: 'Level 2 · Everyday',
    title: 'Street & Café Flow',
    subtitle: 'Ordering, changing orders & asking routes',
    goal: 'Hold a 3-turn conversation at a café or metro station with gentle bilingual guidance',
  },
  {
    id: 'confident',
    step: 3,
    badge: 'Level 3 · Confident',
    title: 'Workplace & Opinions',
    subtitle: 'Explain your work & handle surprise follow-ups',
    goal: 'Speak clearly about your project or opinion and answer an unexpected pushback',
  },
  {
    id: 'advanced',
    step: 4,
    badge: 'Level 4 · Advanced',
    title: 'Fluency Under Pressure',
    subtitle: 'Fast counters, idioms & multi-speaker twists',
    goal: 'Debate cleanly without switching languages under rapid real-world pressure',
  },
];

export function buildLangPathScenario(levelObj, profile) {
  const nativeSpec = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetSpec = findLanguage(profile?.targetLang, 'en-IN');
  const name = (profile?.name || 'Learner').trim();
  const city = (profile?.city || 'Jaipur').trim();

  const openingLine = `Welcome ${name}! Let's practice ${levelObj.badge} (${levelObj.title}) from ${nativeSpec.name} to ${targetSpec.name} inside a real ${city} scenario. I will guide you step-by-step — tap Hold to Speak whenever you're ready, or tap ${nativeSpec.name} Coach if you need help!`;
  return {
    loc: {
      id: 'lang_path',
      cityId: 'studio',
      title: `${targetSpec.name} · ${levelObj.title}`,
      subtitle: levelObj.subtitle,
      npcName: 'Meera · Language Coach',
      aspectRatio: '16 / 9',
      accent: '#0f766e',
      goal: levelObj.goal,
      memoryAnchor: `${city} Language Gym`,
      greetings: [openingLine],
      twists: ['Now handle a small real-world surprise politely in your target language!'],
    },
    brief: {
      topic: `${levelObj.badge}: ${levelObj.title} (${levelObj.subtitle})`,
      goal: levelObj.goal,
      openingLine,
      speakerName: 'Meera · Language Coach',
      speakerGender: 'female',
      speakerRole: 'moderator',
    },
  };
}
