import { MessageSquare, Mic, Users } from 'lucide-react';

export default function SceneStageVisual({ location, isSpeakingNpc, isListeningUser }) {
  const isCafe = location.id === 'cafe';
  const isOffice = location.id === 'office';
  const isPark = location.id === 'park';

  if (!isCafe && !isOffice && !isPark) {
    const Icon =
      location.id === 'debate' ? MessageSquare : location.id === 'networking' ? Users : Mic;
    return (
      <div className="scene-visual-wrap">
        <div className="studio-live-stage" style={{ '--accent': location.accent }}>
          <div className="studio-spotlight studio-spotlight--1" />
          <div className="studio-spotlight studio-spotlight--2" />

          <div className={`studio-stage-emblem ${isSpeakingNpc ? 'is-speaking' : ''}`}>
            <Icon size={40} />
          </div>
          <h3>{location.title}</h3>
          <p>{location.npcName}</p>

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

            {isSpeakingNpc && <div className="speaker-ring speaker-ring--interviewer" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-office" aria-hidden="true" />}
          </>
        ) : (
          <>
            <div className="park-fountain" aria-hidden="true">
              <span className="fountain-drop fountain-drop--1" />
              <span className="fountain-drop fountain-drop--2" />
              <span className="fountain-drop fountain-drop--3" />
              <span className="fountain-ripple fountain-ripple--1" />
              <span className="fountain-ripple fountain-ripple--2" />
            </div>

            <div className="lamp-glow lamp-glow--park" aria-hidden="true" />

            <div className="motes-layer" aria-hidden="true">
              <span className="park-leaf park-leaf--1" />
              <span className="park-leaf park-leaf--2" />
              <span className="park-leaf park-leaf--3" />
              <span className="mote mote--1" />
              <span className="mote mote--3" />
            </div>

            {isSpeakingNpc && <div className="speaker-ring speaker-ring--park-npc" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-park" aria-hidden="true" />}
          </>
        )}
      </div>
    </div>
  );
}
