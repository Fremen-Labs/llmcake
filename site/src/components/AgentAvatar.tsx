import { useEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import type { AvatarAnimations, AvatarClip } from "@/adapters/api";

type SpriteClip = "idle" | "wave" | "celebrate";
type MoveClip = "hop" | "bounce" | "sway" | "nod" | "dance" | "spin" | "wiggle" | "squash";
type ClipName = SpriteClip | MoveClip;

const MOVES: Record<MoveClip, number> = {
  hop: 800,
  bounce: 1000,
  sway: 1100,
  nod: 900,
  dance: 1200,
  spin: 900,
  wiggle: 800,
  squash: 700,
};
const HOVER_ORDER: ClipName[] = ["wave", "hop", "celebrate", "sway", "dance", "nod", "bounce", "spin", "wiggle", "squash", "idle"];

function isMove(clip: ClipName): clip is MoveClip {
  return clip in MOVES;
}

function clipSpec(animations: AvatarAnimations | undefined, clip: ClipName): AvatarClip | null {
  const row = animations?.[isMove(clip) ? "idle" : clip];
  if (!row || !row.frames || !row.duration_ms) return null;
  return row;
}

function reducedMotion() {
  return typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function AgentAvatar({
  character,
  animations,
  celebrateToken,
  cacheKey,
}: {
  character: string;
  animations?: AvatarAnimations;
  celebrateToken: number;
  cacheKey: number;
}) {
  const [clip, setClip] = useState<ClipName>("idle");
  const [playKey, setPlayKey] = useState(0);
  const playRef = useRef(playKey);
  playRef.current = playKey;
  const hovering = useRef(false);
  const hoverTimer = useRef<number | null>(null);
  const moveTimer = useRef<number | null>(null);
  const spec = clipSpec(animations, clip);
  const spriteClip: SpriteClip = isMove(clip) ? "idle" : clip;

  function stopHover() {
    if (hoverTimer.current !== null) {
      window.clearTimeout(hoverTimer.current);
      hoverTimer.current = null;
    }
  }

  function stopMove() {
    if (moveTimer.current !== null) {
      window.clearTimeout(moveTimer.current);
      moveTimer.current = null;
    }
  }

  function play(name: ClipName) {
    if (isMove(name)) {
      if (reducedMotion() || !animations?.idle) return;
    } else if (!animations?.[name]) {
      return;
    }
    stopMove();
    setClip(name);
    setPlayKey((n) => n + 1);
    if (!isMove(name) || hovering.current) return;
    moveTimer.current = window.setTimeout(() => {
      moveTimer.current = null;
      if (hovering.current) return;
      setClip("idle");
      setPlayKey((n) => n + 1);
    }, MOVES[name]);
  }

  function nextHoverClip(current: ClipName) {
    const i = HOVER_ORDER.indexOf(current);
    const next = HOVER_ORDER[(i + 1) % HOVER_ORDER.length];
    play(next);
    return next;
  }

  function queueHoverAdvance(current: ClipName, wait: number) {
    stopHover();
    hoverTimer.current = window.setTimeout(() => {
      hoverTimer.current = null;
      if (!hovering.current) return;
      const next = nextHoverClip(current);
      const nextWait = isMove(next) ? MOVES[next] : clipSpec(animations, next)?.duration_ms || 900;
      queueHoverAdvance(next, nextWait);
    }, wait);
  }

  useEffect(() => {
    setClip("idle");
    setPlayKey((n) => n + 1);
  }, [character]);

  useEffect(() => {
    if (!celebrateToken || !animations?.celebrate) return;
    stopMove();
    setClip("celebrate");
    setPlayKey((n) => n + 1);
  }, [celebrateToken, animations]);

  useEffect(() => () => {
    stopHover();
    stopMove();
  }, []);

  const stripStyle = useMemo<CSSProperties>(() => {
    if (!spec || !character) return {};
    const frames = spec.frames;
    const loop = spec.loop ? "infinite" : "1";
    return {
      width: `${frames * 100}%`,
      backgroundImage: `url(/v1/avatar/sprites/${character}/${spriteClip}.png?v=${cacheKey})`,
      animation: `agent-avatar-play ${spec.duration_ms}ms steps(${frames}) ${loop} both`,
    };
  }, [spec, character, spriteClip, cacheKey]);

  function startHover() {
    hovering.current = true;
    play("wave");
    queueHoverAdvance("wave", animations?.wave?.duration_ms || 900);
  }

  function endHover() {
    hovering.current = false;
    stopHover();
    stopMove();
    setClip("idle");
    setPlayKey((n) => n + 1);
  }

  if (!spec) {
    return (
      <img
        alt="Agent avatar"
        className="mx-auto h-44 w-40 [image-rendering:pixelated]"
        data-testid="agent-avatar"
        src={`/v1/avatar.png?v=${cacheKey}`}
      />
    );
  }

  return (
    <div
      aria-label="Agent avatar"
      className="agent-avatar-sprite mx-auto h-44 w-40"
      data-clip={clip}
      data-testid="agent-avatar"
      role="img"
      onClick={() => {
        if (!hovering.current) startHover();
        else {
          const next = nextHoverClip(clip);
          queueHoverAdvance(next, isMove(next) ? MOVES[next] : clipSpec(animations, next)?.duration_ms || 900);
        }
      }}
      onMouseEnter={startHover}
      onMouseLeave={endHover}
    >
      <div
        key={`${character}-${clip}-${playKey}`}
        className={`agent-avatar-motion${isMove(clip) ? ` agent-avatar-move-${clip}` : ""}`}
      >
        <div className="agent-avatar-viewport">
          <div
            className="agent-avatar-strip"
            data-play={playKey}
            style={stripStyle}
            onAnimationEnd={(event) => {
              if (clip === "idle" || isMove(clip)) return;
              if (event.currentTarget.dataset.play !== String(playRef.current)) return;
              if (hovering.current) return;
              setClip("idle");
              setPlayKey((n) => n + 1);
            }}
          />
        </div>
      </div>
    </div>
  );
}
