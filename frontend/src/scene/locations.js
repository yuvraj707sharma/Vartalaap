export const COACH_LANGUAGES = [
  { code: 'hi-IN', name: 'Hindi', native: 'हिन्दी' },
  { code: 'bn-IN', name: 'Bengali', native: 'বাংলা' },
  { code: 'ta-IN', name: 'Tamil', native: 'தமிழ்' },
  { code: 'te-IN', name: 'Telugu', native: 'తెలుగు' },
  { code: 'mr-IN', name: 'Marathi', native: 'मराठी' },
  { code: 'gu-IN', name: 'Gujarati', native: 'ગુજરાતી' },
  { code: 'kn-IN', name: 'Kannada', native: 'ಕನ್ನಡ' },
  { code: 'ml-IN', name: 'Malayalam', native: 'മലയാളം' },
  { code: 'pa-IN', name: 'Punjabi', native: 'ਪੰਜਾਬੀ' },
  { code: 'od-IN', name: 'Odia', native: 'ଓଡ଼ିଆ' },
];

export const SKILLS = [
  {
    id: 'english',
    cityId: 'jaipur',
    cityLabel: 'Jaipur · Daily Life',
    title: 'Everyday Spoken English',
    subtitle: 'Order at cafés, handle job interviews, and talk to locals.',
    badge: 'Jaipur Map',
    accent: '#d97706',
  },
  {
    id: 'public_speaking',
    cityId: 'studio',
    cityLabel: 'Bengaluru · Skill Studio',
    title: 'Public Speaking',
    subtitle: 'Deliver a crisp pitch and answer an unexpected audience question.',
    badge: 'Stage Lab',
    accent: '#7c3aed',
  },
  {
    id: 'debate',
    cityId: 'studio',
    cityLabel: 'Bengaluru · Skill Studio',
    title: 'Debating Skills',
    subtitle: 'Take a clear stand and counter sharp opposing arguments.',
    badge: 'Debate Arena',
    accent: '#dc2626',
  },
  {
    id: 'networking',
    cityId: 'studio',
    cityLabel: 'Bengaluru · Skill Studio',
    title: 'Networking & Small Talk',
    subtitle: 'Introduce yourself smoothly at meetups and keep conversations flowing.',
    badge: 'Meetup Lounge',
    accent: '#0284c7',
  },
];

export const JAIPUR_LOCATIONS = [
  {
    id: 'cafe',
    cityId: 'jaipur',
    title: 'Chai & Café',
    subtitle: 'Order Coffee',
    npcName: 'Barista',
    greetings: [
      'Hello sir! Welcome to Chai & Café. What can I get started for you today?',
      'Hey there! Good to see you at Chai & Café. What would you like to order?',
      'Welcome in! Ready whenever you are — what would you like to have?',
    ],
    twists: [
      'Oh! Sorry sir, our cold coffee blender just stopped working. Would you like an iced Americano or hot masala chai instead?',
      'Actually, we just ran out of regular milk — we only have almond or oat milk left. Would one of those work?',
      'Sure thing! By the way, our card machine is down right now — will UPI or cash be okay with you?',
    ],
    goal: 'Order a cold coffee with less sugar',
    memoryAnchor: 'Espresso Counter',
    sceneSvg: '/scenes/cafe-scene.svg',
    aspectRatio: '16 / 9',
    accent: '#d97706',
    hotspot: { left: '31.1%', top: '44.5%' },
  },
  {
    id: 'office',
    cityId: 'jaipur',
    title: 'IT Office',
    subtitle: 'Job Interview',
    npcName: 'Interviewer',
    greetings: [
      'Hello! Please have a seat. Could you introduce yourself and walk me through your main project?',
      'Hi, welcome! Let us start simple — tell me a little about yourself and something you built recently.',
    ],
    twists: [
      'Interesting project! Quick curveball though: why would someone use your app instead of a normal chatbot?',
      'Nice introduction! Suppose you only had 48 hours to fix or improve one thing in it — what would you pick?',
    ],
    goal: 'Introduce yourself and explain your project',
    memoryAnchor: 'Interview Whiteboard',
    sceneSvg: '/scenes/office-scene.svg',
    aspectRatio: '16 / 9',
    accent: '#2563eb',
    hotspot: { left: '53.0%', top: '17.5%' },
  },
  {
    id: 'park',
    cityId: 'jaipur',
    title: 'City Park',
    subtitle: 'Ask for Directions',
    npcName: 'Park Local',
    greetings: [
      'Hello! You look like you are searching for somewhere. Do you need directions?',
      'Hi there! Nice afternoon in the park — are you trying to find a place nearby?',
    ],
    twists: [
      'I can help! Just a heads-up though, the east park gate is closed for repairs today — do you mind taking the slightly longer side lane?',
      'Sure, walk past the fountain! Wait — do you want the faster shortcut through the market or the quiet main road?',
    ],
    goal: 'Ask for directions to the nearest Metro Station',
    memoryAnchor: 'Central Fountain',
    sceneSvg: '/scenes/park-scene.svg',
    aspectRatio: '4 / 3',
    accent: '#16a34a',
    hotspot: { left: '64.4%', top: '43.2%' },
  },
];

export const STUDIO_LOCATIONS = [
  {
    id: 'public_speaking',
    cityId: 'studio',
    title: 'Public Speaking Stage',
    subtitle: '45s Pitch + Q&A',
    npcName: 'Stage Host',
    greetings: [
      'Welcome to the stage! You have 30 seconds — pitch an app or idea you care about to the audience.',
      'The mic is yours! Tell the room in two or three clear sentences what problem you want to solve.',
    ],
    twists: [
      'Great opening! Quick audience question: how do you stop learners from losing interest after three days?',
      'Strong hook! Wait — what if a learner is shy in a noisy hostel room? How does your idea help them?',
    ],
    goal: 'Pitch an idea clearly and handle a live audience question',
    memoryAnchor: 'Stage Podium',
    accent: '#7c3aed',
  },
  {
    id: 'debate',
    cityId: 'studio',
    title: 'Debate Arena',
    subtitle: 'Defend Your Stance',
    npcName: 'Debate Partner',
    greetings: [
      'Today’s motion: "AI tutors help shy learners more than traditional classrooms." What is your opening argument?',
      'Let’s debate! Do you think AI speaking apps build real confidence, or do they make learners over-dependent?',
    ],
    twists: [
      'Good point! Still, if an AI rescues you in Hindi every time you pause, won’t that stop you from thinking in English?',
      'Fair argument — yet can any screen ever replace the pressure of looking a real person in the eye?',
    ],
    goal: 'State your argument clearly and counter a sharp rebuttal',
    memoryAnchor: 'Debate Lectern',
    accent: '#dc2626',
  },
  {
    id: 'networking',
    cityId: 'studio',
    title: 'Meetup Lounge',
    subtitle: 'Networking & Small Talk',
    npcName: 'Product Builder',
    greetings: [
      'Hey! Great event today, isn’t it? I’m Aarav — I build developer tools. What brings you here?',
      'Hi there! Grabbing a quick coffee between talks — what are you studying or building these days?',
    ],
    twists: [
      'Oh cool! Funny coincidence, my team is looking for curious interns soon — what is one project you are proud of?',
      'That sounds awesome! My next talk starts in two minutes — give me the 15-second version of what you want to learn next!',
    ],
    goal: 'Introduce yourself naturally and keep a 2-way chat going',
    memoryAnchor: 'Coffee Table',
    accent: '#0284c7',
  },
];

export const LOCATIONS = [...JAIPUR_LOCATIONS, ...STUDIO_LOCATIONS];

export const PREVIEW_PINS = [
  { id: 'mall', title: 'Shopping Mall', left: '28.8%', top: '27.5%' },
  { id: 'bank', title: 'Bank', left: '48.2%', top: '32.0%' },
  { id: 'metro', title: 'Metro Station', left: '75.0%', top: '32.5%' },
  { id: 'college', title: 'College Campus', left: '72.7%', top: '51.0%' },
  { id: 'start', title: 'Starting Point', left: '40.7%', top: '79.5%' },
];

export function createSessionScenario(loc) {
  const seed = Date.now() + Math.floor(Math.random() * 10000);
  const greeting = loc.greetings[seed % loc.greetings.length];
  const twistPrompt = loc.twists[seed % loc.twists.length];
  return { ...loc, sessionSeed: seed, greeting, twistPrompt };
}
