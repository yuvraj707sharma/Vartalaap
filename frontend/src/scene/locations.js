export const LOCATIONS = [
  {
    id: 'cafe',
    title: 'Chai & Café',
    subtitle: 'Order Coffee',
    npcName: 'Barista',
    greeting: 'Hello sir! Welcome to Chai & Café. What would you like to order?',
    goal: 'Order a cold coffee with less sugar',
    sceneSvg: '/scenes/cafe-scene.svg',
    aspectRatio: '16 / 9',
    accent: '#d97706',
    hotspot: { left: '31.1%', top: '44.5%' },
  },
  {
    id: 'park',
    title: 'City Park',
    subtitle: 'Ask for Directions',
    npcName: 'Park Local',
    greeting: 'Hello! You look like you are searching for a place. Need directions?',
    goal: 'Ask for directions to the nearest Metro Station',
    sceneSvg: '/scenes/park-scene.svg',
    aspectRatio: '4 / 3',
    accent: '#16a34a',
    hotspot: { left: '64.4%', top: '43.2%' },
  },
];

export const PREVIEW_PINS = [
  { id: 'mall', title: 'Shopping Mall', left: '28.8%', top: '27.5%' },
  { id: 'bank', title: 'Bank', left: '48.2%', top: '32.0%' },
  { id: 'office', title: 'IT Office', left: '53.0%', top: '17.5%' },
  { id: 'metro', title: 'Metro Station', left: '75.0%', top: '32.5%' },
  { id: 'college', title: 'College Campus', left: '72.7%', top: '51.0%' },
  { id: 'start', title: 'Starting Point', left: '40.7%', top: '79.5%' },
];
