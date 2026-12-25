export default function SceneStageVisual({ location, isSpeakingNpc, isListeningUser }) {
  const isCafe = location.id === 'cafe';

  return (
    <div className="scene-visual-wrap">
      <div
        className={`scene-visual-frame ${isCafe ? 'is-cafe' : 'is-park'}`}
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
            {/* Replace baked-in chat icon with the Vartalaap logo */}
            <div className="svg-logo-patch svg-logo-patch--cafe" aria-hidden="true">
              <img src="/logo.svg" alt="" />
            </div>

            {/* Rising coffee steam from kettle & espresso cups */}
            <div className="cafe-steam cafe-steam--kettle" aria-hidden="true">
              <span className="steam-wisp steam-wisp--1" />
              <span className="steam-wisp steam-wisp--2" />
              <span className="steam-wisp steam-wisp--3" />
            </div>
            <div className="cafe-steam cafe-steam--cups" aria-hidden="true">
              <span className="steam-wisp steam-wisp--1" />
              <span className="steam-wisp steam-wisp--2" />
            </div>

            {/* Warm sunlight shimmer through open café windows */}
            <div className="sunbeam sunbeam--1" aria-hidden="true" />
            <div className="sunbeam sunbeam--2" aria-hidden="true" />

            {/* Warm pendant lamp halos */}
            <div className="lamp-glow lamp-glow--1" aria-hidden="true" />
            <div className="lamp-glow lamp-glow--2" aria-hidden="true" />

            {/* Floating sunlit motes */}
            <div className="motes-layer" aria-hidden="true">
              <span className="mote mote--1" />
              <span className="mote mote--2" />
              <span className="mote mote--3" />
              <span className="mote mote--4" />
            </div>

            {/* Active speaker pulse rings on Barista / You */}
            {isSpeakingNpc && <div className="speaker-ring speaker-ring--barista" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-cafe" aria-hidden="true" />}
          </>
        ) : (
          <>
            {/* Fountain water spray & expanding water ripples */}
            <div className="park-fountain" aria-hidden="true">
              <span className="fountain-drop fountain-drop--1" />
              <span className="fountain-drop fountain-drop--2" />
              <span className="fountain-drop fountain-drop--3" />
              <span className="fountain-ripple fountain-ripple--1" />
              <span className="fountain-ripple fountain-ripple--2" />
            </div>

            {/* Park lamp warm glow */}
            <div className="lamp-glow lamp-glow--park" aria-hidden="true" />

            {/* Drifting breeze leaves / golden pollen */}
            <div className="motes-layer" aria-hidden="true">
              <span className="park-leaf park-leaf--1" />
              <span className="park-leaf park-leaf--2" />
              <span className="park-leaf park-leaf--3" />
              <span className="mote mote--1" />
              <span className="mote mote--3" />
            </div>

            {/* Active speaker pulse rings on Park Local / You */}
            {isSpeakingNpc && <div className="speaker-ring speaker-ring--park-npc" aria-hidden="true" />}
            {isListeningUser && <div className="speaker-ring speaker-ring--you-park" aria-hidden="true" />}
          </>
        )}
      </div>
    </div>
  );
}
