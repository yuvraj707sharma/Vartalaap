import { ArrowRight, BrainCircuit, MessageSquare, Mic, Sparkles, Users } from 'lucide-react';

export default function SceneStageVisual({
  location,
  speakerMeta,
  visualFlow,
  thumbnailUrl,
  onAskVisualNode,
  isSpeakingNpc,
  isListeningUser,
}) {
  const isCafe = location.id === 'cafe';
  const isOffice = location.id === 'office';
  const isPark = location.id === 'park';

  if (location.id === 'learn_skill' && visualFlow?.nodes?.length > 0) {
    const displaySpeaker = speakerMeta?.name || location.initialSpeakerName || location.npcName;
    return (
      <div className="scene-visual-wrap">
        <div className="learn-visual-board">
          <div className="learn-visual-board__top">
            {thumbnailUrl && (
              <img
                src={thumbnailUrl}
                alt={location.customTopic || location.title}
                className="learn-visual-thumb"
                loading="lazy"
              />
            )}
            <div className="learn-visual-meta">
              <span className="studio-pill studio-pill--desi">
                {displaySpeaker} · Live Concept Board
              </span>
              <h3>{visualFlow.title || location.customTopic || location.title}</h3>
              {visualFlow.caption && <p>{visualFlow.caption}</p>}
            </div>
          </div>

          <div className="visual-flow-track">
            {visualFlow.nodes.map((node, i) => (
              <div key={`${node.label}-${i}`} className="visual-flow-step">
                <button
                  type="button"
                  className={`visual-node-card ${isSpeakingNpc && i === 1 ? 'is-pulsing' : ''}`}
                  onClick={() => onAskVisualNode?.(node)}
                  title={`Ask ${displaySpeaker} about ${node.label}`}
                >
                  <span className="visual-node-card__emoji">{node.emoji || '✨'}</span>
                  <strong>{node.label}</strong>
                  <small>{node.subLabel}</small>
                </button>
                {i < visualFlow.nodes.length - 1 && (
                  <ArrowRight className="visual-arrow" size={16} aria-hidden="true" />
                )}
              </div>
            ))}
          </div>

          <div className="learn-visual-board__foot">
            <div className={`studio-wave ${isSpeakingNpc || isListeningUser ? 'is-active' : ''}`}>
              <span />
              <span />
              <span />
              <span />
              <span />
            </div>
            <span className="learn-visual-hint">Tap any block above to ask Golu about it</span>
          </div>
        </div>
      </div>
    );
  }

  if (!isCafe && !isOffice && !isPark) {
    const Icon =
      location.id === 'debate'
        ? MessageSquare
        : location.id === 'learn_skill'
          ? BrainCircuit
          : location.id === 'networking'
            ? Users
            : Mic;

    const displaySpeaker = speakerMeta?.name || location.initialSpeakerName || location.npcName;
    const displayGender = speakerMeta?.gender || location.initialSpeakerGender || '';
    const displayTopic = location.customTopic || location.subtitle;

    return (
      <div className="scene-visual-wrap">
        <div className="studio-live-stage" style={{ '--accent': location.accent }}>
          <div className="studio-spotlight studio-spotlight--1" />
          <div className="studio-spotlight studio-spotlight--2" />

          <div className="studio-stage-pills">
            {location.id === 'learn_skill' ? (
              <span className="studio-pill studio-pill--desi">Desi ELI5 Buddy</span>
            ) : (
              <span className="studio-pill">
                <Sparkles size={12} /> {location.title}
              </span>
            )}
            {displayGender && (
              <span className="studio-pill studio-pill--voice">
                {displayGender === 'male' ? '♂ Male Voice' : '♀ Female Voice'}
              </span>
            )}
          </div>

          <div className={`studio-stage-emblem ${isSpeakingNpc ? 'is-speaking' : ''}`}>
            <Icon size={36} />
          </div>
          <h3>{displaySpeaker}</h3>
          <p className="studio-topic-sub">{displayTopic}</p>

          <div className={`studio-wave ${isSpeakingNpc || isListeningUser ? 'is-active' : ''}`}>
            <span />
            <span />
            <span />
            <span />
            <span />
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="scene-visual-wrap">
      <div
        className={`scene-visual-frame ${
          isCafe ? 'is-cafe' : isOffice ? 'is-office' : 'is-park'
        }`}
        style={{ aspectRatio: location.aspectRatio }}
      >
        <img
          src={location.sceneSvg}
          alt={location.title}
          className="scene-svg-artwork"
          loading="lazy"
          decoding="async"
          draggable={false}
        />

        {isCafe ? (
          <>
            <div className="svg-logo-patch svg-logo-patch--cafe" aria-hidden="true">
              <img src="/logo.svg" alt="" />
            </div>

            <div className="cafe-steam cafe-steam--kettle" aria-hidden="true">
              <span className="steam-wisp steam-wisp--1" />
              <span className="steam-wisp steam-wisp--2" />
              <span className="steam-wisp steam-wisp--3" />
            </div>
            <div className="cafe-steam cafe-steam--cups" aria-hidden="true">
              <span className="steam-wisp steam-wisp--1" />
              <span className="steam-wisp steam-wisp--2" />
            </div>

            <div className="sunbeam sunbeam--1" aria-hidden="true" />
            <div className="sunbeam sunbeam--2" aria-hidden="true" />

            <div className="lamp-glow lamp-glow--1" aria-hidden="true" />
            <div className="lamp-glow lamp-glow--2" aria-hidden="true" />

            <div className="motes-layer" aria-hidden="true">
              <span className="mote mote--1" />
              <span className="mote mote--2" />
              <span className="mote mote--3" />
              <span className="mote mote--4" />
            </div>

            {isSpeakingNpc && <div className="speaker-ring speaker-ring--barista" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-cafe" aria-hidden="true" />}
          </>
        ) : isOffice ? (
          <>
            <div className="svg-logo-patch svg-logo-patch--office" aria-hidden="true">
              <img src="/logo.svg" alt="" />
            </div>

            <div className="sunbeam sunbeam--office-1" aria-hidden="true" />
            <div className="sunbeam sunbeam--office-2" aria-hidden="true" />

            <div className="lamp-glow lamp-glow--office-1" aria-hidden="true" />
            <div className="lamp-glow lamp-glow--office-2" aria-hidden="true" />

            <div className="office-laptop-glow" aria-hidden="true" />

            <div className="motes-layer" aria-hidden="true">
              <span className="mote mote--1" />
              <span className="mote mote--2" />
              <span className="mote mote--4" />
            </div>

            {isSpeakingNpc && (
              <div className="speaker-ring speaker-ring--interviewer" aria-hidden="true" />
            )}
            {isListeningUser && (
              <div className="speaker-ring speaker-ring--you-office" aria-hidden="true" />
            )}
          </>
        ) : (
          <>
            <div className="svg-logo-patch svg-logo-patch--park" aria-hidden="true">
              <img src="/logo.svg" alt="" />
            </div>

            <div className="park-fountain-spray" aria-hidden="true">
              <span className="fountain-drop fountain-drop--1" />
              <span className="fountain-drop fountain-drop--2" />
              <span className="fountain-drop fountain-drop--3" />
              <span className="fountain-ripple" />
            </div>

            <div className="park-sunlight" aria-hidden="true" />

            <div className="park-birds" aria-hidden="true">
              <svg className="sky-bird sky-bird--1" viewBox="0 0 36 16" fill="none">
                <path d="M2 10 Q9 2 18 9 Q27 2 34 10" stroke="#7c7264" strokeWidth="1.6" strokeLinecap="round" />
              </svg>
              <svg className="sky-bird sky-bird--2" viewBox="0 0 36 16" fill="none">
                <path d="M2 10 Q9 3 18 9 Q27 3 34 10" stroke="#8a8072" strokeWidth="1.4" strokeLinecap="round" />
              </svg>
            </div>

            <div className="motes-layer" aria-hidden="true">
              <span className="mote mote--1" />
              <span className="mote mote--2" />
              <span className="mote mote--3" />
              <span className="mote mote--4" />
            </div>

            {isSpeakingNpc && <div className="speaker-ring speaker-ring--park-local" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-park" aria-hidden="true" />}
          </>
        )}
      </div>
    </div>
  );
}
