import { useCallback, useEffect, useReducer, useRef, useState } from 'react';
import {
  ArrowLeft,
  Bookmark,
  BrainCircuit,
  Briefcase,
  Check,
  CheckCircle2,
  Clock,
  Coffee,
  Eye,
  FileUp,
  Flag,
  Headphones,
  HelpCircle,
  Keyboard,
  Lightbulb,
  MessageSquare,
  Mic,
  Newspaper,
  Radio,
  Send,
  Sparkles,
  Trees,
  Users,
  Volume2,
  VolumeX,
  X,
  Zap,
} from 'lucide-react';
import SceneStageVisual from './SceneStageVisual.jsx';
import { findLanguage } from '../scene/locations.js';
import {
  isSfxMuted,
  playApplauseBurst,
  playCelebrationChime,
  playFluentChime,
  playMicChime,
  playPowerupDing,
  playStrikeBuzzer,
  setSfxMuted,
  startStageAmbience,
  stopStageAmbience,
} from '../utils/ambience.js';
import {
  createStreamingMp3Player,
  playAudioBase64,
  playVoice,
  prefetchVoice,
  stopVoice,
  unlockVoiceAudio,
} from '../utils/voice.js';
import { RealtimeVoiceClient } from '../utils/realtimeVoice.js';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

function formatTimer(sec) {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

function SessionClock({ running }) {
  const [elapsedSec, setElapsedSec] = useState(0);
  useEffect(() => {
    if (!running) return undefined;
    const t = setInterval(() => setElapsedSec((prev) => prev + 1), 1000);
    return () => clearInterval(t);
  }, [running]);
  return <span>{formatTimer(elapsedSec)}</span>;
}

const COACH_INIT = {
  phase: 'idle', // 'idle' | 'hint' | 'rehearsal' | 'solo' | 'completed'
  step: 0,
  helpLevel: 0,
  cleanStreak: 0,
  mustRepeatSolo: false,
  rehearsalTarget: '',
  rehearsalAttempts: 0,
  hintText: '',
  tutorPopup: null,
  coachPraiseMsg: '',
  completed: false,
  reportCard: null,
};

function coachReducer(state, action) {
  switch (action.type) {
    case 'SHOW_HINT':
      return {
        ...state,
        phase: action.mustRepeatSolo ? 'solo' : 'hint',
        hintText: action.hintText,
        helpLevel: action.nextHelpLevel ?? 1,
        mustRepeatSolo: Boolean(action.mustRepeatSolo),
        tutorPopup: null,
        coachPraiseMsg: '',
      };
    case 'SHOW_TUTOR': {
      const nextTarget = action.targetLine || '';
      const isRetry = Boolean(action.rehearsalActive && !action.rehearsalPassed && state.rehearsalTarget);
      return {
        ...state,
        phase: 'rehearsal',
        hintText: '',
        coachPraiseMsg: '',
        mustRepeatSolo: false,
        helpLevel: action.nextHelpLevel ?? 2,
        cleanStreak: action.resetStreak ? 0 : state.cleanStreak,
        rehearsalTarget: nextTarget,
        rehearsalAttempts: isRetry ? state.rehearsalAttempts + 1 : 0,
        tutorPopup: action.tutorPopup,
      };
    }
    case 'COACH_PRAISE':
      return {
        ...state,
        phase: 'solo',
        hintText: '',
        tutorPopup: null,
        rehearsalTarget: '',
        rehearsalAttempts: 0,
        mustRepeatSolo: true,
        helpLevel: 0,
        coachPraiseMsg: action.coachPraiseMsg,
      };
    case 'NPC_TURN':
      return {
        ...state,
        phase: action.completed ? 'completed' : 'idle',
        step: action.nextStep ?? state.step + 1,
        hintText: '',
        tutorPopup: null,
        rehearsalTarget: '',
        rehearsalAttempts: 0,
        coachPraiseMsg: '',
        mustRepeatSolo: false,
        helpLevel: 0,
        cleanStreak: action.completed ? state.cleanStreak : state.cleanStreak + 1,
        completed: Boolean(action.completed) || state.completed,
        reportCard: action.reportCard ?? state.reportCard,
      };
    case 'CLEAR_POPUP_ON_SOLO_MIC':
      return { ...state, tutorPopup: null };
    case 'CLOSE_TUTOR':
      return { ...state, phase: 'idle', tutorPopup: null, rehearsalTarget: '', rehearsalAttempts: 0 };
    case 'PREPARE_COACH_ESCALATION':
      return { ...state, rehearsalTarget: '', rehearsalAttempts: 0 };
    case 'FORCE_SOLO':
      return {
        ...state,
        phase: 'solo',
        tutorPopup: null,
        rehearsalTarget: '',
        rehearsalAttempts: 0,
        mustRepeatSolo: true,
      };
    case 'RESET_SCENE':
      return { ...COACH_INIT };
    default:
      return state;
  }
}

function renderDiffWords(beforeText = '', afterText = '') {
  const a = beforeText.trim().split(/\s+/).filter(Boolean);
  const b = afterText.trim().split(/\s+/).filter(Boolean);
  const aLower = new Set(a.map((w) => w.toLowerCase().replace(/[^a-z0-9\u0900-\u0d7f]/g, '')));
  const bLower = new Set(b.map((w) => w.toLowerCase().replace(/[^a-z0-9\u0900-\u0d7f]/g, '')));
  return {
    beforeTokens: a.map((w) => ({
      word: w,
      changed: !bLower.has(w.toLowerCase().replace(/[^a-z0-9\u0900-\u0d7f]/g, '')),
    })),
    afterTokens: b.map((w) => ({
      word: w,
      changed: !aLower.has(w.toLowerCase().replace(/[^a-z0-9\u0900-\u0d7f]/g, '')),
    })),
  };
}

export default function ConversationScene({
  location,
  profile,
  coachLang = 'hi-IN',
  nativeLang,
  targetLang,
  savedPhrases,
  onSavePhrase,
  onAutoCapturePhrase,
  onBack,
  onComplete,
}) {
  const effectiveNativeLang = nativeLang || profile?.nativeLang || coachLang || 'hi-IN';
  const effectiveTargetLang = targetLang || profile?.targetLang || 'en-IN';
  const coachSpec = findLanguage(effectiveNativeLang, 'hi-IN');
  const targetSpec = findLanguage(effectiveTargetLang, 'en-IN');
  const npcReplyLang =
    location.id === 'learn_skill' || location.id === 'lang_path'
      ? effectiveNativeLang
      : effectiveTargetLang;
  const hasAuditoriumAmbience = location.id === 'public_speaking' || location.id === 'debate';

  const initialSpeaker = {
    name: location.initialSpeakerName || location.npcName,
    gender: location.initialSpeakerGender || 'female',
    role: location.initialSpeakerRole || 'npc',
  };

  const [messages, setMessages] = useState([
    {
      role: 'npc',
      text: location.greeting,
      quiz: location.starterQuiz || null,
      isSurprise: false,
      speakerName: initialSpeaker.name,
      speakerGender: initialSpeaker.gender,
      speakerRole: initialSpeaker.role,
    },
  ]);
  const [activeSpeaker, setActiveSpeaker] = useState(initialSpeaker);
  const activeSpeakerRef = useRef(initialSpeaker);
  activeSpeakerRef.current = activeSpeaker;
  const panelSeqRef = useRef(0);
  const idleNudgeCountRef = useRef(0);
  const [coachState, dispatchCoach] = useReducer(coachReducer, COACH_INIT);
  const {
    step,
    helpLevel,
    cleanStreak,
    mustRepeatSolo,
    rehearsalTarget,
    rehearsalAttempts,
    hintText,
    tutorPopup,
    coachPraiseMsg,
    completed,
    reportCard,
  } = coachState;
  const rehearsalTargetRef = useRef('');
  rehearsalTargetRef.current = rehearsalTarget;
  const [quizAnswers, setQuizAnswers] = useState({});
  const [visualFlow, setVisualFlow] = useState(location.visualFlow || null);
  const [composure, setComposure] = useState(80);
  const [stanceSignal, setStanceSignal] = useState('composed');
  const [hearts, setHearts] = useState(3);
  const [combo, setCombo] = useState(0);
  const [sessionXp, setSessionXp] = useState(0);
  const [xpPopup, setXpPopup] = useState(null);
  const [sfxMutedState, setSfxMutedState] = useState(() => isSfxMuted());
  const hadRescueRef = useRef(false);
  const sessionXpRef = useRef(0);
  sessionXpRef.current = sessionXp;
  const [isRecording, setIsRecording] = useState(false);
  const [isThinking, setIsThinking] = useState(false);
  const [isSpeakingNpc, setIsSpeakingNpc] = useState(false);
  const [audioFirst, setAudioFirst] = useState(false);
  const [ambienceOn, setAmbienceOn] = useState(false);
  const [showBullets, setShowBullets] = useState(false);
  const [revealedMsgs, setRevealedMsgs] = useState({});
  const [handsFree, setHandsFree] = useState(false);
  const [docContext, setDocContext] = useState('');
  const [activeGoal, setActiveGoal] = useState(location.goal);
  const [activeTwist, setActiveTwist] = useState(location.twistPrompt);
  const [docTopic, setDocTopic] = useState('');
  const [isParsingDoc, setIsParsingDoc] = useState(false);
  const [showTextFallback, setShowTextFallback] = useState(false);
  const [textDraft, setTextDraft] = useState('');
  const [statusNote, setStatusNote] = useState('Hold Mic (or Space) to speak');

  const turnCount = messages.filter((m) => m.role === 'user').length;

  const docInputRef = useRef(null);
  const turnAbortRef = useRef(null);

  const mediaRecorderRef = useRef(null);
  const chunksRef = useRef([]);
  const recognitionRef = useRef(null);
  const speechTranscriptRef = useRef('');
  const recordStartRef = useRef(0);
  const messagesEndRef = useRef(null);
  const completedSentRef = useRef(false);
  const rtClientRef = useRef(null);
  const wsStreamRef = useRef(null);
  const wsStreamingActiveRef = useRef(false);
  const wsPartialRef = useRef('');
  const streamPlayerRef = useRef(null);
  const wsCallbacksRef = useRef({});
  const vadCleanupRef = useRef(null);
  const stopRecordingRef = useRef(() => {});
  const holdingMicRef = useRef(false);
  const activeStreamRef = useRef(null);

  const playServerOrFetchVoice = useCallback(
    (text, role, lang, inlineData, speakerMetaOverride = null) => {
      const onStart = () => {
        if (role === 'npc') setIsSpeakingNpc(true);
      };
      const onEnd = () => {
        if (role === 'npc') setIsSpeakingNpc(false);
      };
      const meta = speakerMetaOverride || activeSpeakerRef.current;
      if (inlineData?.audioBase64) {
        return playAudioBase64({
          base64: inlineData.audioBase64,
          mimeType: inlineData.audioMimeType || 'audio/mpeg',
          speaker: inlineData.audioSpeaker || '',
          model: inlineData.audioModel || 'bulbul:v4-flash',
          fallbackText: text,
          role,
          languageCode: lang,
          onStart,
          onEnd,
        });
      }
      return playVoice({
        text,
        role,
        languageCode: lang,
        sceneId: location.id,
        nativeLang: effectiveNativeLang,
        targetLang: effectiveTargetLang,
        speakerGender: meta?.gender || 'female',
        speakerRole: meta?.role || 'npc',
        clonedVoiceId: profile?.clonedVoiceId || '',
        useVoiceClone: Boolean(profile?.useVoiceClone),
        onStart,
        onEnd,
      });
    },
    [location.id, effectiveNativeLang, effectiveTargetLang, profile?.clonedVoiceId, profile?.useVoiceClone]
  );

  const speakLine = useCallback(
    (text, role, lang, speakerMetaOverride = null) =>
      playServerOrFetchVoice(text, role, lang, null, speakerMetaOverride),
    [playServerOrFetchVoice]
  );

  // Opening greeting or live multi-speaker Debate Panel kickoff (Ananya -> Rohan -> Meera)
  useEffect(() => {
    const seq = ++panelSeqRef.current;
    const panel = Array.isArray(location.openingPanel) && location.openingPanel.length > 1
      ? location.openingPanel
      : null;

    if (!panel) {
      speakLine(location.greeting, 'npc', npcReplyLang, {
        gender: location.initialSpeakerGender || 'female',
        role: location.initialSpeakerRole || 'npc',
      });
      return () => {
        panelSeqRef.current += 1;
        stopVoice();
        stopStageAmbience();
      };
    }

    let cancelled = false;
    const runPanel = async () => {
      // Prefetch upcoming panelist audio immediately so voice handoffs feel instant
      panel.slice(1).forEach((pl) => {
        prefetchVoice({
          text: pl.text,
          role: 'npc',
          languageCode: npcReplyLang,
          sceneId: location.id,
          nativeLang: effectiveNativeLang,
          targetLang: effectiveTargetLang,
          speakerGender: pl.speakerGender,
          speakerRole: pl.speakerRole,
        });
      });

      const first = panel[0];
      setStatusNote(`${first.speakerName} opened the motion — other panelists are jumping in...`);
      await speakLine(first.text, 'npc', npcReplyLang, {
        gender: first.speakerGender,
        role: first.speakerRole,
      });

      for (let i = 1; i < panel.length; i += 1) {
        if (cancelled || seq !== panelSeqRef.current) return;
        await new Promise((r) => setTimeout(r, 260));
        if (cancelled || seq !== panelSeqRef.current) return;

        const pl = panel[i];
        const nextMeta = {
          name: pl.speakerName,
          gender: pl.speakerGender,
          role: pl.speakerRole,
        };
        setActiveSpeaker(nextMeta);
        setMessages((prev) => [
          ...prev,
          {
            role: 'npc',
            text: pl.text,
            isSurprise: false,
            speakerName: pl.speakerName,
            speakerGender: pl.speakerGender,
            speakerRole: pl.speakerRole,
          },
        ]);
        setStatusNote(`${pl.speakerName} is speaking — hold Mic anytime to jump in!`);
        await speakLine(pl.text, 'npc', npcReplyLang, {
          gender: pl.speakerGender,
          role: pl.speakerRole,
        });
      }

      if (!cancelled && seq === panelSeqRef.current) {
        setStatusNote('Your turn! Hold Mic (or Space) to weigh in on the debate.');
      }
    };

    runPanel();
    return () => {
      cancelled = true;
      panelSeqRef.current += 1;
      stopVoice();
      stopStageAmbience();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [location.sessionSeed]);

  // If the learner stays quiet in Debate Arena, panelists keep the debate alive instead of dead silence
  useEffect(() => {
    if (
      location.id !== 'debate' ||
      completed ||
      isRecording ||
      isThinking ||
      isSpeakingNpc ||
      tutorPopup ||
      hintText ||
      idleNudgeCountRef.current >= 2
    ) {
      return undefined;
    }

    const timer = setTimeout(() => {
      const nIdx = idleNudgeCountRef.current;
      idleNudgeCountRef.current += 1;
      const isRohan = nIdx % 2 === 0;
      const nextSpeaker = isRohan
        ? { name: 'Rohan · Pro-Motion', gender: 'male', role: 'opponent_1' }
        : { name: 'Meera · Counter-Debater', gender: 'female', role: 'opponent_2' };
      const topicShort = location.customTopic || 'this issue';
      const nudgeText = isRohan
        ? `Hey ${profile?.name || 'there'}, silence helps nobody on ${topicShort}! Tell us one quick reason—for or against?`
        : `Meera here—don't sit on the fence! Even one bold sentence about ${topicShort} shifts the room.`;

      setActiveSpeaker(nextSpeaker);
      setMessages((prev) => [
        ...prev,
        {
          role: 'npc',
          text: nudgeText,
          isSurprise: false,
          speakerName: nextSpeaker.name,
          speakerGender: nextSpeaker.gender,
          speakerRole: nextSpeaker.role,
        },
      ]);
      setStatusNote(`${nextSpeaker.name} nudged you — hold Mic to reply!`);
      speakLine(nudgeText, 'npc', npcReplyLang, {
        gender: nextSpeaker.gender,
        role: nextSpeaker.role,
      });
    }, 9000);

    return () => clearTimeout(timer);
  }, [
    completed,
    hintText,
    isRecording,
    isSpeakingNpc,
    isThinking,
    location.customTopic,
    location.id,
    npcReplyLang,
    profile?.name,
    speakLine,
    tutorPopup,
  ]);

  const toggleAmbience = () => {
    if (ambienceOn) {
      stopStageAmbience();
      setAmbienceOn(false);
      return;
    }
    const ok = startStageAmbience(location.id === 'debate' ? 'debate' : 'auditorium');
    setAmbienceOn(ok);
  };

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, hintText, tutorPopup, reportCard]);

  useEffect(() => () => turnAbortRef.current?.abort(), []);

  const applyTurnResponse = useCallback(
    (data, { skipAudio = false } = {}) => {
      if (typeof data.composureScore === 'number' && data.composureScore > 0) {
        setComposure(data.composureScore);
      }
      if (data.stanceSignal) {
        setStanceSignal(data.stanceSignal);
      }

      if (data.mode === 'hint') {
        const clue = data.hintText || `Try speaking one polite sentence in ${targetSpec.name}.`;
        dispatchCoach({
          type: 'SHOW_HINT',
          hintText: clue,
          nextHelpLevel: data.nextHelpLevel ?? 1,
          mustRepeatSolo: Boolean(data.mustRepeatSolo),
        });
        setCombo(0);
        setStatusNote(data.mustRepeatSolo ? 'Your turn alone — say it yourself.' : 'Quick spoken hint — hold Mic and try again!');
        if (!skipAudio && clue) {
          playServerOrFetchVoice(clue, 'tutor', effectiveNativeLang, data);
        }
      } else if (data.mode === 'tutor' || data.mode === 'upgrade') {
        const gentle = data.mode === 'upgrade';
        if (!gentle) {
          hadRescueRef.current = true;
          setHearts((h) => Math.max(0, h - 1));
          playStrikeBuzzer();
        }
        setCombo(0);
        const targetLine = data.rehearsalTarget || data.suggestedEnglish || '';
        const isRetry = Boolean(data.rehearsalActive && !data.rehearsalPassed && rehearsalTargetRef.current);
        dispatchCoach({
          type: 'SHOW_TUTOR',
          targetLine,
          nextHelpLevel: data.nextHelpLevel ?? (data.mode === 'upgrade' ? 0 : 2),
          resetStreak: data.mode !== 'upgrade',
          rehearsalActive: data.rehearsalActive,
          rehearsalPassed: data.rehearsalPassed,
          tutorPopup: {
            tutorHindi: data.tutorHindi,
            suggestedEnglish: data.suggestedEnglish,
            wordByWord: data.wordByWord || [],
            wordStatus: data.wordStatus || [],
            rehearsalRetry: isRetry,
          },
        });
        setStatusNote(
          gentle
            ? 'One tweak — say the sharper line once.'
            : `Practicing with ${coachSpec.name} Coach — hold Mic and say it with me.`
        );
        if (data.suggestedEnglish && onAutoCapturePhrase) {
          onAutoCapturePhrase({
            english: data.suggestedEnglish,
            hindi: data.tutorHindi || `${coachSpec.name} Coach rescue`,
            sceneTitle: location.title,
            memoryAnchor: location.memoryAnchor || '',
          });
        }
        if (!skipAudio && data.tutorHindi) {
          playServerOrFetchVoice(data.tutorHindi, 'tutor', effectiveNativeLang, data);
        }
      } else if (data.mode === 'coach_praise') {
        playPowerupDing();
        setHearts((h) => Math.min(3, h + 1));
        setSessionXp((x) => x + 15);
        setXpPopup('+15 XP Comeback!');
        setTimeout(() => setXpPopup(null), 1700);
        dispatchCoach({
          type: 'COACH_PRAISE',
          coachPraiseMsg: data.tutorHindi || 'Now say it directly to them, in your own words.',
        });
        setStatusNote('Coach praised you! Now hold Mic and say it directly without help.');
        if (!skipAudio && data.tutorHindi) {
          playServerOrFetchVoice(data.tutorHindi, 'tutor', effectiveNativeLang, data);
        }
      } else {
        if (!data.completed) {
          const nextCombo = data.stanceSignal === 'caved' ? 0 : combo + 1;
          setCombo(nextCombo);
          const turnGain = 15 + Math.min(3, nextCombo) * 5;
          setSessionXp((x) => x + turnGain);
          setXpPopup(nextCombo >= 2 ? `+${turnGain} XP · 🔥 ${nextCombo}x Flow` : `+${turnGain} XP`);
          setTimeout(() => setXpPopup(null), 1700);
          playFluentChime();
        }

        const nextSpeaker = {
          name: data.speakerName || activeSpeaker.name,
          gender: data.speakerGender || activeSpeaker.gender,
          role: data.speakerRole || activeSpeaker.role,
        };
        setActiveSpeaker(nextSpeaker);

        const reply = data.npcReply || 'Thank you!';
        if (data.visualFlow?.nodes?.length > 0) {
          setVisualFlow(data.visualFlow);
        }
        setMessages((prev) => [
          ...prev,
          {
            role: 'npc',
            text: reply,
            quiz: data.quiz || null,
            isSurprise: Boolean(data.isSurprise),
            speakerName: nextSpeaker.name,
            speakerGender: nextSpeaker.gender,
            speakerRole: nextSpeaker.role,
          },
        ]);

        let nextReportCard = null;
        if (data.completed && !completedSentRef.current) {
          completedSentRef.current = true;
          stopStageAmbience();
          setAmbienceOn(false);
          playApplauseBurst();
          playCelebrationChime();
          const finalComposure = typeof data.composureScore === 'number' ? data.composureScore : composure;
          const earnedStars = finalComposure >= 75 && !hadRescueRef.current ? 3 : finalComposure >= 75 ? 2 : 1;
          const totalXp = sessionXpRef.current + earnedStars * 15;
          setSessionXp(totalXp);
          nextReportCard = { ...(data.reportCard || {}), earnedStars, totalXp };
          setStatusNote('Session complete! Check your Report Card below.');
          onComplete(location.id, data.reportCard?.realLifeTask, totalXp, earnedStars);
        } else if (data.isSurprise) {
          setStatusNote(`Surprise twist! Respond naturally in ${targetSpec.name}.`);
        } else {
          setStatusNote('Your turn — keep the conversation flowing!');
        }

        dispatchCoach({
          type: 'NPC_TURN',
          nextStep: data.nextStep ?? step + 1,
          completed: Boolean(data.completed),
          reportCard: nextReportCard,
        });

        if (!skipAudio) {
          playServerOrFetchVoice(reply, 'npc', npcReplyLang, data, nextSpeaker);
        }
      }
    },
    [
      activeSpeaker.gender,
      activeSpeaker.name,
      activeSpeaker.role,
      coachSpec.name,
      combo,
      composure,
      effectiveNativeLang,
      location.id,
      location.memoryAnchor,
      location.title,
      npcReplyLang,
      onAutoCapturePhrase,
      onComplete,
      playServerOrFetchVoice,
      step,
      targetSpec.name,
    ]
  );

  wsCallbacksRef.current = {
    onPartial: (text) => {
      wsPartialRef.current = text;
      if (text) setStatusNote(`Hearing: "${text}"`);
      const words = (text || '').trim().split(/\s+/).filter(Boolean).length;
      if (words >= 48) stopRecordingRef.current?.();
    },
    onUserTranscript: (text) => {
      const cleaned = (text || '').trim();
      if (cleaned && !rehearsalTargetRef.current) {
        setMessages((prev) => [...prev, { role: 'user', text: cleaned }]);
      }
    },
    onTurnResult: (data) => {
      setIsThinking(false);
      applyTurnResponse(data, { skipAudio: true });
      const role = data.mode === 'tutor' || data.mode === 'upgrade' || data.mode === 'coach_praise' || data.mode === 'hint'
        ? 'tutor'
        : 'npc';
      const lang = role === 'tutor' ? effectiveNativeLang : npcReplyLang;
      const text = role === 'tutor' ? (data.tutorHindi || data.hintText) : data.npcReply;
      if (text) {
        streamPlayerRef.current = createStreamingMp3Player({
          fallbackText: text,
          role,
          languageCode: lang,
          onStart: () => {
            if (role === 'npc') setIsSpeakingNpc(true);
          },
          onEnd: () => {
            if (role === 'npc') setIsSpeakingNpc(false);
          },
        });
      }
    },
    onAudioChunk: (b64) => {
      streamPlayerRef.current?.pushChunk(b64);
    },
    onAudioDone: () => {
      streamPlayerRef.current?.finish();
      streamPlayerRef.current = null;
    },
    onQuotaExceeded: (msg) => {
      setIsThinking(false);
      setIsRecording(false);
      streamPlayerRef.current = null;
      setStatusNote(msg?.error || 'Free ₹20.00 demo limit reached for this session.');
    },
  };

  useEffect(() => {
    const client = new RealtimeVoiceClient({
      onPartial: (t) => wsCallbacksRef.current.onPartial?.(t),
      onUserTranscript: (t) => wsCallbacksRef.current.onUserTranscript?.(t),
      onTurnResult: (d) => wsCallbacksRef.current.onTurnResult?.(d),
      onAudioStart: () => {},
      onAudioChunk: (c) => wsCallbacksRef.current.onAudioChunk?.(c),
      onAudioDone: () => wsCallbacksRef.current.onAudioDone?.(),
      onQuotaExceeded: (m) => wsCallbacksRef.current.onQuotaExceeded?.(m),
    });
    client.connect();
    rtClientRef.current = client;
    return () => {
      client.dispose();
      rtClientRef.current = null;
    };
  }, []);

  const submitTurn = useCallback(
    async (spokenText, hesitationMs = 0, overrideHelpLevel = helpLevel, finishSession = false) => {
      const cleaned = spokenText.trim();
      if (isThinking) return;

      const isRehearsal = Boolean(rehearsalTarget && !finishSession && hesitationMs === 0);
      const updatedHistory = cleaned && !isRehearsal
        ? [...messages, { role: 'user', text: cleaned }]
        : messages;

      if (cleaned && !isRehearsal) {
        setMessages(updatedHistory);
      }

      setIsThinking(true);
      setStatusNote(finishSession ? 'Preparing your Report Card...' : isRehearsal ? 'Coach checking your pronunciation...' : 'Replying...');

      turnAbortRef.current?.abort();
      const ctrl = new AbortController();
      turnAbortRef.current = ctrl;

      try {
        const res = await fetch(`${API_BASE}/api/turn`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          signal: ctrl.signal,
          body: JSON.stringify({
            sceneId: location.id,
            userName: profile?.name || '',
            userCity: profile?.city || location.city || 'Jaipur',
            goal: activeGoal,
            history: updatedHistory,
            userText: cleaned,
            hesitationMs,
            step,
            turnCount: updatedHistory.filter((m) => m.role === 'user').length,
            finishSession,
            helpLevel: overrideHelpLevel,
            cleanStreak,
            mustRepeatSolo,
            rehearsalTarget: finishSession ? '' : rehearsalTarget,
            rehearsalAttempts: finishSession ? 0 : rehearsalAttempts,
            twistPrompt: activeTwist,
            sessionSeed: location.sessionSeed,
            includeAudio: true,
            coachLang: effectiveNativeLang,
            nativeLang: effectiveNativeLang,
            targetLang: effectiveTargetLang,
            clonedVoiceId: profile?.clonedVoiceId || '',
            useVoiceClone: Boolean(profile?.useVoiceClone),
            customTopic: location.customTopic || '',
            liveContext: location.liveContext || '',
            documentContext: docContext,
          }),
        });
        const data = await res.json();
        if (res.status === 429 || data?.code === 'quota_exceeded') {
          setStatusNote(data?.error || 'Free ₹20.00 demo limit reached for this session.');
          return;
        }
        applyTurnResponse(data);
      } catch (err) {
        if (err?.name !== 'AbortError') {
          setStatusNote('Connection issue — please try speaking again.');
        }
      } finally {
        if (turnAbortRef.current === ctrl) turnAbortRef.current = null;
        setIsThinking(false);
      }
    },
    [
      activeGoal,
      activeTwist,
      applyTurnResponse,
      docContext,
      effectiveNativeLang,
      effectiveTargetLang,
      helpLevel,
      cleanStreak,
      isThinking,
      location.customTopic,
      location.id,
      location.liveContext,
      location.sessionSeed,
      messages,
      mustRepeatSolo,
      profile?.name,
      rehearsalAttempts,
      rehearsalTarget,
      step,
    ]
  );

  const submitVoiceTurn = useCallback(
    async (audioBlob, fallbackTranscript, hesitationMs) => {
      if (isThinking) return;

      const isRehearsal = Boolean(rehearsalTarget);
      setIsThinking(true);
      setStatusNote(isRehearsal ? 'Coach checking your speech word by word...' : 'Understanding & replying...');

      turnAbortRef.current?.abort();
      const ctrl = new AbortController();
      turnAbortRef.current = ctrl;

      try {
        const form = new FormData();
        if (audioBlob && audioBlob.size > 400) {
          const cleanType = (audioBlob.type || 'audio/webm').split(';')[0].trim().toLowerCase();
          const ext = cleanType.includes('mp4') ? 'mp4' : cleanType.includes('ogg') ? 'ogg' : 'webm';
          form.append('file', audioBlob, `speech.${ext}`);
        }
        form.append(
          'payload',
          JSON.stringify({
            sceneId: location.id,
            userName: profile?.name || '',
            userCity: profile?.city || location.city || 'Jaipur',
            goal: activeGoal,
            history: messages,
            fallbackTranscript: fallbackTranscript.trim(),
            hesitationMs,
            step,
            turnCount: messages.filter((m) => m.role === 'user').length + 1,
            helpLevel,
            cleanStreak,
            mustRepeatSolo,
            rehearsalTarget,
            rehearsalAttempts,
            twistPrompt: activeTwist,
            sessionSeed: location.sessionSeed,
            includeAudio: true,
            coachLang: effectiveNativeLang,
            nativeLang: effectiveNativeLang,
            targetLang: effectiveTargetLang,
            clonedVoiceId: profile?.clonedVoiceId || '',
            useVoiceClone: Boolean(profile?.useVoiceClone),
            customTopic: location.customTopic || '',
            liveContext: location.liveContext || '',
            documentContext: docContext,
          })
        );

        const res = await fetch(`${API_BASE}/api/voice-turn`, {
          method: 'POST',
          signal: ctrl.signal,
          body: form,
        });
        const data = await res.json();
        if (res.status === 429 || data?.code === 'quota_exceeded') {
          setStatusNote(data?.error || 'Free ₹20.00 demo limit reached for this session.');
          return;
        }
        const finalTranscript = (data.transcript || fallbackTranscript || '').trim();
        if (finalTranscript && !isRehearsal && data.mode !== 'tutor' && data.mode !== 'coach_praise') {
          setMessages((prev) => [...prev, { role: 'user', text: finalTranscript }]);
        }
        applyTurnResponse(data);
      } catch (err) {
        if (err?.name !== 'AbortError') {
          setStatusNote('Connection issue — please try speaking again.');
        }
      } finally {
        if (turnAbortRef.current === ctrl) turnAbortRef.current = null;
        setIsThinking(false);
      }
    },
    [
      activeGoal,
      activeTwist,
      applyTurnResponse,
      docContext,
      effectiveNativeLang,
      effectiveTargetLang,
      helpLevel,
      cleanStreak,
      isThinking,
      location.customTopic,
      location.id,
      location.liveContext,
      location.sessionSeed,
      messages,
      mustRepeatSolo,
      profile?.name,
      rehearsalAttempts,
      rehearsalTarget,
      step,
    ]
  );

  const startRecording = useCallback(async () => {
    if (isRecording || isThinking || completed) return;
    if (!handsFree && !holdingMicRef.current) return;
    panelSeqRef.current += 1; // Let learner interrupt opening debate panel anytime
    stopVoice();
    rtClientRef.current?.cancel();
    streamPlayerRef.current = null;
    setIsSpeakingNpc(false);
    if (mustRepeatSolo) {
      dispatchCoach({ type: 'CLEAR_POPUP_ON_SOLO_MIC' });
    }
    unlockVoiceAudio();
    playMicChime('start');
    recordStartRef.current = performance.now();
    speechTranscriptRef.current = '';
    wsPartialRef.current = '';
    wsStreamingActiveRef.current = false;

    const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (SpeechRec) {
      try {
        const rec = new SpeechRec();
        rec.lang = npcReplyLang;
        rec.interimResults = true;
        rec.continuous = true;
        rec.onresult = (event) => {
          let combined = '';
          for (let i = 0; i < event.results.length; i++) {
            combined += event.results[i][0].transcript + ' ';
          }
          speechTranscriptRef.current = combined.trim();
          if (speechTranscriptRef.current) setStatusNote(`Hearing: "${speechTranscriptRef.current}"`);
          if (speechTranscriptRef.current.split(/\s+/).filter(Boolean).length >= 48) {
            stopRecordingRef.current?.();
          }
        };
        if (handsFree) {
          rec.onspeechend = () => {
            setTimeout(() => {
              if (speechTranscriptRef.current.trim()) {
                stopRecordingRef.current?.();
              }
            }, 650);
          };
        }
        rec.start();
        recognitionRef.current = rec;
      } catch {
        // Ignore speech recognition error
      }
    }

    if (navigator.mediaDevices?.getUserMedia) {
      try {
        const stream = await navigator.mediaDevices.getUserMedia({ audio: true });

        // Guard against click-release while getUserMedia permission/device promise was resolving
        if (!handsFree && !holdingMicRef.current) {
          stream.getTracks().forEach((t) => t.stop());
          try { recognitionRef.current?.stop(); } catch {}
          setStatusNote('Hold down the Mic button while speaking, then release.');
          return;
        }
        activeStreamRef.current = stream;

        // In Hands-Free mode, watch mic energy and auto-stop ~1.05s after trailing silence.
        if (handsFree) {
          try {
            const AudioCtx = window.AudioContext || window.webkitAudioContext;
            if (AudioCtx) {
              const vadCtx = new AudioCtx();
              if (vadCtx.state === 'suspended') {
                vadCtx.resume().catch(() => {});
              }
              const src = vadCtx.createMediaStreamSource(stream);
              const analyser = vadCtx.createAnalyser();
              analyser.fftSize = 1024;
              src.connect(analyser);
              const samples = new Float32Array(analyser.fftSize);
              let heardSpeech = false;
              let lastLoudAt = performance.now();

              const timer = setInterval(() => {
                analyser.getFloatTimeDomainData(samples);
                let sum = 0;
                for (let i = 0; i < samples.length; i += 1) sum += samples[i] * samples[i];
                const rms = Math.sqrt(sum / samples.length);
                const now = performance.now();
                if (rms > 0.014 || speechTranscriptRef.current.trim().length > 0) {
                  heardSpeech = true;
                  lastLoudAt = now;
                } else if (heardSpeech && now - lastLoudAt > 1050) {
                  stopRecordingRef.current?.();
                } else if (!heardSpeech && now - recordStartRef.current > 8500) {
                  stopRecordingRef.current?.();
                }
              }, 110);

              const maxTurnTimer = setTimeout(() => {
                stopRecordingRef.current?.();
              }, 25000);

              vadCleanupRef.current = () => {
                clearInterval(timer);
                clearTimeout(maxTurnTimer);
                try { src.disconnect(); } catch {}
                try { if (vadCtx.state !== 'closed') vadCtx.close(); } catch {}
              };
            }
          } catch {
            // Fall back to manual tap-to-stop if AudioContext is unavailable
          }
        } else {
          const maxHoldTimer = setTimeout(() => {
            holdingMicRef.current = false;
            stopRecordingRef.current?.();
          }, 25000);
          vadCleanupRef.current = () => clearTimeout(maxHoldTimer);
        }

        if (rtClientRef.current?.isConnected() && rtClientRef.current.startStreamingMic(stream, location.id, npcReplyLang)) {
          wsStreamRef.current = stream;
          wsStreamingActiveRef.current = true;
          setIsRecording(true);
          setStatusNote(
            handsFree
              ? 'Hands-Free active — speak naturally, pauses auto-send'
              : mustRepeatSolo
                ? 'Solo attempt — streaming live...'
                : 'Streaming live... release when finished'
          );
          return;
        }

        let recorder;
        try {
          recorder = new MediaRecorder(stream, { audioBitsPerSecond: 16000 });
        } catch {
          recorder = new MediaRecorder(stream);
        }
        chunksRef.current = [];
        recorder.ondataavailable = (e) => {
          if (e.data.size > 0) chunksRef.current.push(e.data);
        };
        recorder.onstop = () => {
          stream.getTracks().forEach((t) => t.stop());
          activeStreamRef.current = null;
          const durationMs = Math.round(performance.now() - recordStartRef.current);
          const fallbackTranscript = speechTranscriptRef.current;
          // Strip ";codecs=..." suffix so iOS Safari audio/mp4 and Chrome audio/webm parse cleanly on Sarvam STT.
          const cleanMime = (recorder.mimeType || 'audio/webm').split(';')[0].trim().toLowerCase();
          const blob = new Blob(chunksRef.current, { type: cleanMime });
          if (!handsFree && durationMs < 320 && !fallbackTranscript) {
            setStatusNote('Too quick! Press and HOLD the Mic button while you speak.');
            return;
          }
          const hesitationMs = !fallbackTranscript && blob.size <= 400 && durationMs > 900 ? 3000 : 0;
          submitVoiceTurn(blob, fallbackTranscript, hesitationMs);
        };
        recorder.start();
        mediaRecorderRef.current = recorder;
        setIsRecording(true);
        setStatusNote(
          handsFree
            ? 'Hands-Free active — speak naturally, pauses auto-send'
            : mustRepeatSolo
              ? 'Solo attempt — speaking without help...'
              : 'Listening... release when finished'
        );
        return;
      } catch {
        holdingMicRef.current = false;
        // Mic permission denied
      }
    }

    holdingMicRef.current = false;
    setShowTextFallback(true);
    setStatusNote('Mic unavailable — type your reply below or tap Coach to test!');
  }, [completed, handsFree, isRecording, isThinking, location.id, mustRepeatSolo, npcReplyLang, submitVoiceTurn]);

  const stopRecording = useCallback(() => {
    holdingMicRef.current = false;
    if (!isRecording) return;
    setIsRecording(false);
    playMicChime('stop');
    vadCleanupRef.current?.();
    vadCleanupRef.current = null;
    try {
      recognitionRef.current?.stop();
    } catch {
      // Ignore
    }

    if (wsStreamingActiveRef.current) {
      wsStreamingActiveRef.current = false;
      try {
        wsStreamRef.current?.getTracks().forEach((t) => t.stop());
      } catch {
        // ignore
      }
      wsStreamRef.current = null;

      const durationMs = Math.round(performance.now() - recordStartRef.current);
      const fallback = (wsPartialRef.current || speechTranscriptRef.current || '').trim();
      const hesitationMs = !fallback && durationMs > 900 ? 3000 : 0;
      const sent = rtClientRef.current?.finishTurn({
        sceneId: location.id,
        userName: profile?.name || '',
        userCity: profile?.city || location.city || 'Jaipur',
        goal: activeGoal,
        history: messages,
        fallbackTranscript: fallback,
        hesitationMs,
        step,
        turnCount: messages.filter((m) => m.role === 'user').length + 1,
        helpLevel,
        cleanStreak,
        mustRepeatSolo,
        rehearsalTarget,
        rehearsalAttempts,
        twistPrompt: activeTwist,
        sessionSeed: location.sessionSeed,
        coachLang: effectiveNativeLang,
        nativeLang: effectiveNativeLang,
        targetLang: effectiveTargetLang,
        clonedVoiceId: profile?.clonedVoiceId || '',
        useVoiceClone: Boolean(profile?.useVoiceClone),
        customTopic: location.customTopic || '',
        liveContext: location.liveContext || '',
        documentContext: docContext,
      });
      if (sent) {
        setIsThinking(true);
        setStatusNote('Replying live...');
        return;
      }
    }

    try {
      if (mediaRecorderRef.current && mediaRecorderRef.current.state !== 'inactive') {
        mediaRecorderRef.current.stop();
      }
    } catch {
      // Ignore
    }
  }, [
    activeGoal,
    activeTwist,
    docContext,
    effectiveNativeLang,
    effectiveTargetLang,
    helpLevel,
    cleanStreak,
    isRecording,
    location.customTopic,
    location.id,
    location.liveContext,
    location.sessionSeed,
    messages,
    mustRepeatSolo,
    profile?.name,
    rehearsalAttempts,
    rehearsalTarget,
    step,
  ]);

  stopRecordingRef.current = stopRecording;

  useEffect(() => () => vadCleanupRef.current?.(), []);

  useEffect(() => {
    const isInteractiveElement = (target) => {
      if (!target) return false;
      const tag = target.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || tag === 'BUTTON') return true;
      if (target.isContentEditable) return true;
      if (target.closest?.('[role="dialog"]')) return true;
      return false;
    };
    const onKeyDown = (e) => {
      if (e.code === 'Space' && !e.repeat) {
        if (isInteractiveElement(e.target) || isInteractiveElement(document.activeElement)) return;
        e.preventDefault();
        holdingMicRef.current = true;
        startRecording();
      }
    };
    const onKeyUp = (e) => {
      if (e.code === 'Space') {
        holdingMicRef.current = false;
        if (isRecording) {
          e.preventDefault();
          stopRecording();
        }
      }
    };
    const onGlobalPointerRelease = () => {
      if (holdingMicRef.current) {
        holdingMicRef.current = false;
        if (isRecording && !handsFree) {
          stopRecording();
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    window.addEventListener('keyup', onKeyUp);
    window.addEventListener('pointerup', onGlobalPointerRelease);
    window.addEventListener('pointercancel', onGlobalPointerRelease);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('keyup', onKeyUp);
      window.removeEventListener('pointerup', onGlobalPointerRelease);
      window.removeEventListener('pointercancel', onGlobalPointerRelease);
    };
  }, [handsFree, isRecording, startRecording, stopRecording]);

  const handleFinishSession = () => {
    if (isThinking || completed) return;
    unlockVoiceAudio();
    submitTurn('', 0, 0, true);
  };

  const handleNeedHintOrCoach = () => {
    if (isThinking || completed) return;
    unlockVoiceAudio();
    dispatchCoach({ type: 'PREPARE_COACH_ESCALATION' });
    // HelpLevel 1 returns 2-3 starter keywords (Mode: "hint") in the new freeze ladder
    submitTurn('', 3200, 1);
  };

  const handleEscalateToCoach = () => {
    if (isThinking || completed) return;
    unlockVoiceAudio();
    dispatchCoach({ type: 'PREPARE_COACH_ESCALATION' });
    // HelpLevel 0 returns full bilingual coaching & rehearsal card (Mode: "tutor")
    submitTurn('', 3200, 0);
  };

  const handlePracticeSolo = () => {
    dispatchCoach({ type: 'FORCE_SOLO' });
    setStatusNote('Now say it yourself directly to them! Hold Mic or Space.');
  };

  const handleSelectQuizOption = (msgIdx, optIdx, quiz) => {
    if (quizAnswers[msgIdx] || isThinking || completed) return;
    const isCorrect = optIdx === quiz.correctIndex;
    setQuizAnswers((prev) => ({ ...prev, [msgIdx]: { selectedIdx: optIdx, isCorrect } }));
    playMicChime(isCorrect ? 'start' : 'stop');
    const chosenText = quiz.options[optIdx];
    setTimeout(() => {
      submitTurn(
        `Quick quiz answer: "${chosenText}" (${isCorrect ? 'correct' : 'wrong'})`,
        0,
        0,
        false
      );
    }, 800);
  };

  const handleUploadDoc = async (e) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file || isParsingDoc || isThinking || completed) return;

    unlockVoiceAudio();
    setIsParsingDoc(true);
    setStatusNote('Reading your document with Sarvam Vision (Document AI)...');

    try {
      const form = new FormData();
      form.append('file', file);
      form.append('sceneId', location.id);
      const res = await fetch(`${API_BASE}/api/doc-parse`, {
        method: 'POST',
        body: form,
      });
      const data = await res.json();
      if (!res.ok || data?.error || !data?.openingQuestion) {
        setStatusNote(data?.error || 'Could not parse document — try a clearer PDF or image.');
        return;
      }

      setDocContext(data.extractedText || '');
      setDocTopic(data.topicTitle || 'Feynman Notes');
      setActiveGoal(data.goal || 'Teach your uploaded notes & catch the mistake');
      setActiveTwist(
        data.feynmanMisconception ||
          'Wait — does that still work if all assumptions change?'
      );
      dispatchCoach({ type: 'RESET_SCENE' });
      setMessages([{
        role: 'npc',
        text: data.openingQuestion,
        isSurprise: false,
        speakerName: activeSpeaker.name,
        speakerGender: activeSpeaker.gender,
        speakerRole: activeSpeaker.role,
      }]);
      setStatusNote(`Feynman Teach Mode (${data.topicTitle}) — explain out loud!`);
      speakLine(data.openingQuestion, 'npc', npcReplyLang);
    } catch {
      setStatusNote('Document upload failed — check connection and retry.');
    } finally {
      setIsParsingDoc(false);
    }
  };

  const supportsDocUpload = ['office', 'public_speaking', 'debate', 'learn_skill', 'networking'].includes(
    location.id
  );

  const isPhraseSaved = (english) => savedPhrases.some((p) => p.english === english);

  const stanceMeta =
    stanceSignal === 'contradicted'
      ? { label: 'Contradiction Risk', tone: 'warn' }
      : stanceSignal === 'caved_pressure'
        ? { label: 'Caved to Pressure', tone: 'warn' }
        : stanceSignal === 'needs_rescue'
          ? { label: 'Needs Rescue', tone: 'alert' }
          : { label: 'Calm & Consistent', tone: 'good' };

  const Icon =
    location.id === 'cafe'
      ? Coffee
      : location.id === 'office'
        ? Briefcase
        : location.id === 'park'
          ? Trees
          : location.id === 'debate'
            ? MessageSquare
            : location.id === 'learn_skill'
              ? BrainCircuit
              : location.id === 'networking'
                ? Users
                : Mic;

  return (
    <div className="scene-overlay">
      <div className="scene-shell">
        <header className="scene-header">
          <button type="button" className="back-btn" onClick={onBack}>
            <ArrowLeft size={16} />
            <span>Back</span>
          </button>

          <div className="scene-header__title">
            <span className="scene-badge" style={{ '--accent': location.accent }}>
              <Icon size={14} />
              {docTopic ? `${location.title} · ${docTopic}` : location.title}
            </span>
            <span className="scene-timer-pill" title="Live session timer">
              <Clock size={12} />
              <SessionClock running={!completed} />
              <span className="scene-turn-tag">
                {completed ? 'Completed' : `Turn ${turnCount}`}
              </span>
            </span>
          </div>

          <div className="scene-header__right">
            {!completed && (
              <div className="stakes-pill" title="Confidence Hearts & Flow Combo">
                <span className="stakes-hearts" aria-label={`${hearts} of 3 hearts`}>
                  {[0, 1, 2].map((i) => (
                    <span key={i} className={`heart-dot ${i < hearts ? 'is-full' : 'is-lost'}`}>
                      ♥
                    </span>
                  ))}
                </span>
                {combo >= 2 && <span className="combo-chip">🔥 {combo}x</span>}
              </div>
            )}
            <button
              type="button"
              className="hud-pill hud-pill--icon"
              onClick={() => {
                const next = !sfxMutedState;
                setSfxMuted(next);
                setSfxMutedState(next);
              }}
              title={sfxMutedState ? 'Unmute micro-SFX' : 'Mute micro-SFX'}
              aria-label={sfxMutedState ? 'Unmute micro-SFX' : 'Mute micro-SFX'}
            >
              {sfxMutedState ? <VolumeX size={14} /> : <Volume2 size={14} />}
            </button>
            {!completed && turnCount >= 1 && (
              <button
                type="button"
                className="finish-session-btn"
                onClick={handleFinishSession}
                disabled={isThinking}
                title="Wrap up session and get Report Card"
              >
                <Flag size={13} />
                <span>Finish &amp; Grade</span>
              </button>
            )}
            <div className="reward-chip">
              {completed ? <CheckCircle2 size={14} /> : <Sparkles size={14} />}
              <span>{completed ? `Done (+${sessionXp} XP)` : `${sessionXp} XP`}</span>
            </div>
            {xpPopup && <span className="floating-xp-pop">{xpPopup}</span>}
          </div>
        </header>

        <div className="mission-strip">
          <span className="mission-strip__label">
            {location.customTopic ? 'Topic' : 'Mission'}
          </span>
          <p>{location.customTopic ? `${location.customTopic} — ${activeGoal}` : activeGoal}</p>
          {location.liveBullets?.length > 0 && (
            <button
              type="button"
              className="live-facts-btn"
              onClick={() => setShowBullets((prev) => !prev)}
            >
              <Newspaper size={13} />
              <span>{showBullets ? 'Hide Live Facts' : `Live Facts (${location.liveBullets.length})`}</span>
            </button>
          )}
        </div>

        {showBullets && location.liveBullets?.length > 0 && (
          <div className="live-facts-drawer">
            <ul>
              {location.liveBullets.map((b, i) => (
                <li key={i}>{b}</li>
              ))}
            </ul>
          </div>
        )}

        <div className="scene-body">
          <div className="scene-diorama-pane">
            <SceneStageVisual
              location={location}
              speakerMeta={activeSpeaker}
              visualFlow={visualFlow}
              thumbnailUrl={location.thumbnailUrl}
              onAskVisualNode={(node) =>
                submitTurn(`Explain "${node.label}" (${node.subLabel}) simply!`, 0, 0, false)
              }
              isSpeakingNpc={isSpeakingNpc}
              isListeningUser={isRecording}
            />
            <div className="diorama-overlay-bar">
              <div className="diorama-status-group">
                <div className="npc-status-pill">
                  <span
                    className={`status-dot ${
                      isThinking ? 'is-busy' : isSpeakingNpc ? 'is-speaking' : completed ? 'is-done' : ''
                    }`}
                  />
                  <span>
                    <b>{activeSpeaker.name}</b> ·{' '}
                    {isThinking
                      ? 'Thinking...'
                      : isSpeakingNpc
                        ? 'Speaking...'
                        : completed
                          ? 'Completed!'
                          : 'Listening'}
                  </span>
                </div>

                {/* Live Consequence Meter backed by sarvam-prism (Tug-of-War in Debate) */}
                {location.id === 'debate' ? (
                  <div className="tug-of-war-meter" title="Live Crowd Persuasion Tug-of-War (Sarvam Prism)">
                    <div className="tug-of-war-meter__labels">
                      <span>You {composure}%</span>
                      <span>Panel {100 - composure}%</span>
                    </div>
                    <div className="tug-of-war-meter__track">
                      <div
                        className="tug-of-war-meter__you"
                        style={{ width: `${Math.max(15, Math.min(85, composure))}%` }}
                      />
                      <span
                        className="tug-of-war-meter__pin"
                        style={{ left: `${Math.max(15, Math.min(85, composure))}%` }}
                      />
                    </div>
                  </div>
                ) : (
                  <div className={`composure-meter is-${stanceMeta.tone}`} title="Live Sarvam Prism Fluency & Consistency Meter">
                    <span className="composure-meter__label">{stanceMeta.label}</span>
                    <div className="composure-meter__track">
                      <div
                        className="composure-meter__fill"
                        style={{ width: `${Math.max(12, Math.min(100, composure))}%` }}
                      />
                    </div>
                    <span className="composure-meter__val">{composure}%</span>
                  </div>
                )}
              </div>

              {!completed && (
                <div className="diorama-overlay-actions">
                  {hasAuditoriumAmbience && (
                    <button
                      type="button"
                      className={`audio-first-btn ${ambienceOn ? 'is-active' : ''}`}
                      onClick={toggleAmbience}
                      title="Toggle auditorium & subtle crowd soundscape"
                    >
                      {ambienceOn ? <Radio size={13} /> : <VolumeX size={13} />}
                      <span>{ambienceOn ? 'Ambience: ON' : 'Stage Audio'}</span>
                    </button>
                  )}
                  {supportsDocUpload && (
                    <>
                      <input
                        ref={docInputRef}
                        type="file"
                        accept=".pdf,image/*"
                        className="sr-only-input"
                        onChange={handleUploadDoc}
                      />
                      <button
                        type="button"
                        className={`doc-upload-btn ${docTopic ? 'is-loaded' : ''}`}
                        onClick={() => docInputRef.current?.click()}
                        disabled={isParsingDoc || isThinking}
                        title="Upload your Resume PDF or Notes photo (Sarvam Document AI) for Feynman Teach Mode"
                      >
                        <FileUp size={13} />
                        <span>
                          {isParsingDoc
                            ? 'Parsing...'
                            : docTopic
                              ? 'Notes Loaded'
                              : 'Upload Notes / CV'}
                        </span>
                      </button>
                    </>
                  )}
                  <button
                    type="button"
                    className={`audio-first-btn ${audioFirst ? 'is-active' : ''}`}
                    onClick={() => setAudioFirst((prev) => !prev)}
                    title="Active Listening: hide NPC text until revealed"
                  >
                    <Headphones size={13} />
                    <span>{audioFirst ? 'Listening: ON' : 'Audio-First'}</span>
                  </button>
                </div>
              )}
            </div>
          </div>

          <div className="scene-chat-pane">
            {!completed ? (
              <>
                <div className="chat-feed">
                  {messages.map((m, idx) => (
                    <div
                      key={idx}
                      className={`chat-bubble chat-bubble--${m.role} ${
                        m.isSurprise ? 'is-surprise' : ''
                      }`}
                    >
                      <div className="chat-bubble__meta">
                        <span>
                          {m.role === 'npc' ? m.speakerName || activeSpeaker.name : 'You'}
                          {m.isSurprise && (
                            <em className="surprise-tag">
                              <Zap size={11} /> Twist!
                            </em>
                          )}
                        </span>
                        {m.role === 'npc' && (
                          <button
                            type="button"
                            className="mini-audio-btn"
                            onClick={() =>
                              speakLine(m.text, 'npc', npcReplyLang, {
                                gender: m.speakerGender,
                                role: m.speakerRole,
                              })
                            }
                            title="Replay voice"
                          >
                            <Volume2 size={13} />
                          </button>
                        )}
                      </div>
                      {m.role === 'npc' && audioFirst && !revealedMsgs[idx] ? (
                        <button
                          type="button"
                          className="reveal-listening-btn"
                          onClick={() => setRevealedMsgs((prev) => ({ ...prev, [idx]: true }))}
                        >
                          <Eye size={13} /> Listen carefully and reply — or tap to reveal text
                        </button>
                      ) : (
                        <p>{m.text}</p>
                      )}
                      {m.quiz && Array.isArray(m.quiz.options) && m.quiz.options.length > 0 && (
                        <div className="mcq-card">
                          <span className="mcq-card__prompt">{m.quiz.prompt}</span>
                          <div className="mcq-options">
                            {m.quiz.options.map((opt, optIdx) => {
                              const picked = quizAnswers[idx];
                              const isSelected = picked?.selectedIdx === optIdx;
                              const isRightOpt = optIdx === m.quiz.correctIndex;
                              let cls = 'mcq-option';
                              if (picked) {
                                if (isRightOpt) cls += ' is-correct';
                                else if (isSelected) cls += ' is-wrong';
                              }
                              return (
                                <button
                                  key={optIdx}
                                  type="button"
                                  className={cls}
                                  disabled={Boolean(picked) || isThinking}
                                  onClick={() => handleSelectQuizOption(idx, optIdx, m.quiz)}
                                >
                                  {opt}
                                </button>
                              );
                            })}
                          </div>
                          {quizAnswers[idx] && m.quiz.explanation && (
                            <p className="mcq-explanation">{m.quiz.explanation}</p>
                          )}
                        </div>
                      )}
                    </div>
                  ))}
                  <div ref={messagesEndRef} />
                </div>

                {/* Stage 1: Gentle Hint Banner */}
                {hintText && !tutorPopup && (
                  <div className="hint-banner" role="status">
                    <div className="hint-banner__top">
                      <span className="hint-banner__label">
                        <Lightbulb size={14} /> Gentle Hint
                      </span>
                      <button
                        type="button"
                        className="hint-escalate-btn"
                        onClick={handleEscalateToCoach}
                      >
                        Still stuck? Ask {coachSpec.name} Coach →
                      </button>
                    </div>
                    <p>{hintText}</p>
                  </div>
                )}

                {/* Stage 2: Human Word-by-Word Coach Rehearsal Card */}
                {tutorPopup && (
                  <div className="tutor-popup" role="region" aria-label={`AI ${coachSpec.name} Coach`}>
                    <div className="tutor-popup__head">
                      <div className="tutor-popup__badge">
                        <Sparkles size={14} />
                        <span>
                          {rehearsalTarget
                            ? `${coachSpec.name} Coach · Word-by-Word Practice`
                            : `AI ${coachSpec.name} Coach (${coachSpec.native})`}
                        </span>
                      </div>
                      <div className="tutor-popup__head-actions">
                        <button
                          type="button"
                          className="mini-audio-btn"
                          onClick={() => speakLine(tutorPopup.tutorHindi, 'tutor', effectiveNativeLang)}
                          title={`Replay ${coachSpec.name} voice`}
                        >
                          <Volume2 size={14} />
                        </button>
                        <button
                          type="button"
                          className="tutor-popup__close"
                          onClick={() => dispatchCoach({ type: 'CLOSE_TUTOR' })}
                          aria-label="Close coach"
                        >
                          <X size={15} />
                        </button>
                      </div>
                    </div>

                    <p className="tutor-popup__hindi">{tutorPopup.tutorHindi}</p>

                    <div className="tutor-popup__english">
                      <span>{tutorPopup.suggestedEnglish}</span>
                      <button
                        type="button"
                        className="hear-btn"
                        onClick={() => speakLine(tutorPopup.suggestedEnglish, 'npc', effectiveTargetLang)}
                      >
                        <Volume2 size={14} />
                        <span>Listen</span>
                      </button>
                    </div>

                    {tutorPopup.wordStatus?.length > 0 && (
                      <div className="word-check-strip" aria-label="Word clarity check">
                        {tutorPopup.wordStatus.map((wc, idx) => (
                          <span
                            key={idx}
                            className={`word-check-pill ${wc.status === 'clear' ? 'is-clear' : 'is-missed'}`}
                          >
                            {wc.status === 'clear' ? '✓ ' : '↻ '}
                            {wc.word}
                          </span>
                        ))}
                      </div>
                    )}

                    {tutorPopup.wordByWord?.length > 0 && (
                      <div className="word-chips">
                        {tutorPopup.wordByWord.map((w, i) => (
                          <div key={i} className="word-chip">
                            <strong>{w.phrase}</strong>
                            <span>{w.meaning}</span>
                          </div>
                        ))}
                      </div>
                    )}

                    <div className="tutor-popup__actions">
                      <button
                        type="button"
                        className="try-line-btn"
                        onClick={handlePracticeSolo}
                      >
                        Skip Rehearsal &amp; Reply Directly →
                      </button>
                    </div>
                  </div>
                )}

                {coachPraiseMsg && !tutorPopup && (
                  <div className="coach-praise-banner" role="status">
                    <span>🎉 {coachPraiseMsg}</span>
                  </div>
                )}

                <div className="scene-controls">
                  {rehearsalTarget && tutorPopup && (
                    <div className="rehearsal-badge">
                      Coach Listening — Hold Mic &amp; repeat the line word by word!
                    </div>
                  )}
                  {mustRepeatSolo && !tutorPopup && !coachPraiseMsg && (
                    <div className="solo-badge">
                      Solo Reply — Say it directly without reading!
                    </div>
                  )}
                  {statusNote && statusNote !== 'Hold Mic (or Space) to speak' && (
                    <p className="status-note">{statusNote}</p>
                  )}

                  <div className="controls-row controls-row--voice-only">
                    <button
                      type="button"
                      className={`mic-hold-btn mic-hold-btn--full ${isRecording ? 'is-recording' : ''}`}
                      onPointerDown={(e) => {
                        e.preventDefault();
                        if (handsFree) {
                          if (isRecording) {
                            stopRecording();
                          } else {
                            holdingMicRef.current = true;
                            startRecording();
                          }
                          return;
                        }
                        holdingMicRef.current = true;
                        e.currentTarget.setPointerCapture?.(e.pointerId);
                        startRecording();
                      }}
                      onPointerUp={(e) => {
                        e.preventDefault();
                        if (!handsFree) {
                          holdingMicRef.current = false;
                          stopRecording();
                        }
                      }}
                      onPointerCancel={() => {
                        if (!handsFree) {
                          holdingMicRef.current = false;
                          stopRecording();
                        }
                      }}
                      onContextMenu={(e) => e.preventDefault()}
                      disabled={isThinking}
                    >
                      <Mic size={19} />
                      <span>
                        {handsFree
                          ? isRecording
                            ? 'Listening... (Tap to Send)'
                            : rehearsalTarget
                              ? 'Tap to Practice with Coach'
                              : 'Tap to Speak'
                          : isRecording
                            ? 'Release to Send'
                            : rehearsalTarget
                              ? 'Hold to Practice with Coach'
                              : mustRepeatSolo
                                ? 'Hold to Say It Yourself'
                                : 'Hold to Speak'}
                      </span>
                    </button>
                    <button
                      type="button"
                      className={`handsfree-toggle-btn ${handsFree ? 'is-active' : ''}`}
                      onClick={() => {
                        unlockVoiceAudio();
                        setHandsFree((prev) => !prev);
                      }}
                      disabled={isRecording}
                      title="Toggle Hands-Free auto-send on silence"
                    >
                      {handsFree ? 'Hands-Free: ON' : 'Hands-Free'}
                    </button>
                    <button
                      type="button"
                      className="controls-hint-btn"
                      onClick={handleNeedHintOrCoach}
                      disabled={isThinking}
                      title="Get a quick spoken hint"
                    >
                      <Lightbulb size={14} />
                      <span>Hint</span>
                    </button>
                    <button
                      type="button"
                      className="controls-hint-btn controls-coach-btn"
                      onClick={handleEscalateToCoach}
                      disabled={isThinking}
                      title={`Open ${coachSpec.name} Voice Coach (speaks aloud immediately)`}
                    >
                      <HelpCircle size={14} />
                      <span>{coachSpec.name} Coach</span>
                    </button>
                  </div>

                  <div className="scene-text-fallback-bar">
                    <button
                      type="button"
                      className="scene-text-fallback-toggle"
                      onClick={() => setShowTextFallback((v) => !v)}
                    >
                      <Keyboard size={13} />
                      <span>{showTextFallback ? 'Hide quiet text input' : 'Type instead (No mic / Quiet mode)'}</span>
                    </button>
                    {showTextFallback && (
                      <form
                        className="scene-text-fallback-form"
                        onSubmit={(e) => {
                          e.preventDefault();
                          const trimmed = textDraft.trim();
                          if (!trimmed || isThinking) return;
                          unlockVoiceAudio();
                          setTextDraft('');
                          submitTurn(trimmed, 0, helpLevel, false);
                        }}
                      >
                        <input
                          type="text"
                          className="v-input"
                          placeholder={
                            rehearsalTarget
                              ? `Type the coached phrase in ${targetSpec.name}...`
                              : `Type in ${targetSpec.name} or ask in ${coachSpec.name} to test...`
                          }
                          value={textDraft}
                          onChange={(e) => setTextDraft(e.target.value)}
                          disabled={isThinking}
                        />
                        <button
                          type="submit"
                          className="primary-btn"
                          disabled={isThinking || !textDraft.trim()}
                          aria-label="Send typed reply"
                        >
                          <Send size={14} />
                        </button>
                      </form>
                    )}
                  </div>
                </div>
              </>
            ) : (
              /* End-of-Scene Report Card & Save Difficult Sentences */
              <div className="report-card-pane">
                <div className="report-card-head">
                  <div className="report-stars-row" aria-label={`${reportCard?.earnedStars || 1} of 3 Mastery Stars`}>
                    {[1, 2, 3].map((s) => (
                      <span key={s} className={`mastery-star ${s <= (reportCard?.earnedStars || 1) ? 'is-earned' : ''}`}>
                        ★
                      </span>
                    ))}
                  </div>
                  <span className="done-badge-lg">
                    <CheckCircle2 size={16} /> +{reportCard?.totalXp || sessionXp || 25} XP &amp; +1 Point!
                  </span>
                  <h3>Session Report Card</h3>
                </div>

                {reportCard && (
                  <>
                    <div className="score-row">
                      <div className="score-tile">
                        <strong>{reportCard.clarityScore}/10</strong>
                        <span>Clarity</span>
                      </div>
                      <div className="score-tile">
                        <strong>{reportCard.confidenceScore}/10</strong>
                        <span>Confidence</span>
                      </div>
                    </div>

                    <div className="report-feedback">
                      <div>
                        <label>What went well</label>
                        <p>{reportCard.strength}</p>
                      </div>
                      <div>
                        <label>How to improve next time</label>
                        <p>{reportCard.improvementTip}</p>
                      </div>
                    </div>

                    {reportCard.consistencyVerdict && (
                      <div className="report-consistency">
                        <label>Consistency &amp; Bias Check (Sarvam Prism)</label>
                        <p>{reportCard.consistencyVerdict}</p>
                      </div>
                    )}

                    {(reportCard.beforeLine || reportCard.afterLine) && (() => {
                      const diff = renderDiffWords(reportCard.beforeLine, reportCard.afterLine);
                      return (
                        <div className="report-diff">
                          <label>Before → After Upgrade</label>
                          {reportCard.beforeLine && (
                            <div className="report-diff__before">
                              <span>You said</span>
                              <p>
                                {diff.beforeTokens.map((t, i) => (
                                  <span key={i} className={t.changed ? 'diff-word-del' : undefined}>
                                    {t.word}{' '}
                                  </span>
                                ))}
                              </p>
                            </div>
                          )}
                          {reportCard.afterLine && (
                            <div className="report-diff__after">
                              <span>Polished</span>
                              <p>
                                {diff.afterTokens.map((t, i) => (
                                  <span key={i} className={t.changed ? 'diff-word-add' : undefined}>
                                    {t.word}{' '}
                                  </span>
                                ))}
                              </p>
                            </div>
                          )}
                        </div>
                      );
                    })()}

                    {reportCard.difficultSentences?.length > 0 && (
                      <div className="report-sentences">
                        <label>Save difficult sentences for later</label>
                        {reportCard.difficultSentences.map((s) => {
                          const saved = isPhraseSaved(s.english);
                          return (
                            <div key={s.english} className="sentence-row">
                              <div>
                                <strong>{s.english}</strong>
                                <span>{s.hindi}</span>
                              </div>
                              <button
                                type="button"
                                className={`save-sentence-btn ${saved ? 'is-saved' : ''}`}
                                onClick={() =>
                                  onSavePhrase({
                                    ...s,
                                    sceneTitle: location.title,
                                    memoryAnchor: location.memoryAnchor || '',
                                  })
                                }
                              >
                                {saved ? <Check size={13} /> : <Bookmark size={13} />}
                                <span>{saved ? 'Saved' : 'Save'}</span>
                              </button>
                            </div>
                          );
                        })}
                      </div>
                    )}

                    {reportCard.realLifeTask && (
                      <div className="report-reallife">
                        <label>Your Real-Life Mini Task</label>
                        <p>{reportCard.realLifeTask}</p>
                      </div>
                    )}
                  </>
                )}

                <button type="button" className="primary-cta" onClick={onBack}>
                  Back to Hub (+1 pt)
                </button>
                <p className="report-powered-foot">
                  Powered by Sarvam AI · Saaras · Prism · 105B · Bulbul
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
