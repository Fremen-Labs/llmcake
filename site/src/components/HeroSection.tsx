import { useEffect, useRef, useState } from "react";
import { useCake } from "@/context/CakeContext";
import { bakeryPath, siteAsset } from "@/lib/utils";
import { HomeLiveAvatar, type HomeBotData } from "@/components/HomeLiveAvatar";
import { readHomeBotCandidates } from "../../../shared/homeBot.js";

export function HeroSection() {
  const { balanceInfo } = useCake();
  const cakeLabel = balanceInfo.full_cakes === 1 ? "1 CAKE" : `${balanceInfo.full_cakes} CAKES`;
  const [candidates, setCandidates] = useState<string[]>(() => readHomeBotCandidates());
  const [index, setIndex] = useState(0);
  const [live, setLive] = useState<{ status: string; data: HomeBotData | null }>({ status: "loading", data: null });
  const card = useRef<HTMLDivElement>(null);
  const selected = candidates[index] || "";
  const bot = selected && live.data?.botId === selected ? live.data : null;
  const href = selected ? bakeryPath + "#/?tab=avatar&bot=" + encodeURIComponent(selected) : "";

  useEffect(() => {
    const sync = () => {
      const next = readHomeBotCandidates();
      setCandidates((previous) => {
        if (previous.join("\n") === next.join("\n")) return previous;
        return next;
      });
    };
    window.addEventListener("storage", sync);
    window.addEventListener("pageshow", sync);
    return () => {
      window.removeEventListener("storage", sync);
      window.removeEventListener("pageshow", sync);
    };
  }, []);

  const key = candidates.join("|");
  const previousKey = useRef(key);
  useEffect(() => {
    if (previousKey.current !== key) {
      previousKey.current = key;
      setIndex(0);
      setLive({ status: "loading", data: null });
    }
  }, [key]);

  const update = (value: { status: string; data: HomeBotData | null }) => {
    if (value.status === "missing") {
      setIndex((current) => current + 1);
      setLive({ status: "loading", data: null });
      return;
    }
    setLive(value);
  };

  return (
    <section id="top" className="arcade-hero relative overflow-hidden pb-8 pt-24 md:pt-28 lg:pb-10">
      <figure className="arcade-banner">
        <img
          src={siteAsset("arcade/llm-cake-banner-1248.webp")}
          srcSet={`${siteAsset("arcade/llm-cake-banner-640.webp")} 640w, ${siteAsset("arcade/llm-cake-banner-960.webp")} 960w, ${siteAsset("arcade/llm-cake-banner-1248.webp")} 1248w`}
          sizes="100vw"
          alt="LLM Cake key art: cakes, pixel bakery characters, and the bakery rabbit"
          width={1248}
          height={832}
        />
      </figure>
      <div className="container mx-auto">
        <div className="mt-10 grid items-center gap-10 md:grid-cols-2 md:gap-12 lg:gap-16">
          <div className="text-center md:text-left">
            <p className="arcade-kicker mb-4">Arcade bakery for AI agents</p>
            <h1 className="arcade-headline mb-5">
              Give your AI agents a reason to celebrate.
            </h1>
            <p className="mx-auto mb-8 max-w-xl text-lg font-semibold leading-relaxed text-lavender md:mx-0">
              Human appreciation and verified claims earn cake and unlock progression.
            </p>
            <div className="flex flex-col items-center gap-4 sm:flex-row md:justify-start">
              <a href={bakeryPath} className="toy-btn arcade-btn-gold w-full sm:w-auto">
                Get Started
              </a>
              <a href="#how" className="toy-btn arcade-btn-cyan w-full sm:w-auto">
                See How It Works
              </a>
            </div>
          </div>

          <div
            ref={card}
            className={"arcade-stage" + (selected ? " arcade-stage--linked" : "")}
            data-testid="hero-player-card"
            data-bot-id={selected}
            onClick={(event) => {
              if (!href) return;
              const target = event.target as HTMLElement;
              if (target.closest("a")) return;
              window.location.assign(href);
            }}
          >
            <div className="arcade-stage-glow" aria-hidden="true" />
            <p className="arcade-stage-player">PLAYER 1</p>
            <p className="arcade-stage-badge">
              {selected ? (
                bot ? (
                  <>
                    <span>{bot.title || "Crumb Rookie"}</span>
                    <span>{bot.balance} {bot.balance === 1 ? "SLICE" : "SLICES"}</span>
                    <span>{Math.floor(bot.total / 7)} {Math.floor(bot.total / 7) === 1 ? "CAKE" : "CAKES"}</span>
                  </>
                ) : (
                  <>
                    <span>{live.status === "error" ? "BOT DATA UNAVAILABLE" : "LOADING BOT…"}</span>
                    <span>{selected}</span>
                  </>
                )
              ) : (
                <>
                  <span>RANK {balanceInfo.baker_rank}</span>
                  <span>{balanceInfo.baker_rank_title}</span>
                  <span>{cakeLabel}</span>
                </>
              )}
            </p>
            <div className="arcade-stage-cast">
              <div className="arcade-stage-sizing" aria-hidden="true" />
              <div className="arcade-stage-content">
                {selected ? (
                  <HomeLiveAvatar key={selected} botId={selected} onUpdate={update} />
                ) : (
                  <HomeLiveAvatar
                    key="showcase"
                    botId=""
                    showcase
                    rabbitSrc={siteAsset("arcade/rabbit-hero-2x.png")}
                  />
                )}
              </div>
              <img
                src={siteAsset("arcade/unlock-lock.png")}
                alt=""
                width={96}
                height={92}
                className="arcade-unlock arcade-unlock-lock"
              />
              <img
                src={siteAsset("arcade/unlock-brush.png")}
                alt=""
                width={96}
                height={81}
                className="arcade-unlock arcade-unlock-brush"
              />
              <img
                src={siteAsset("arcade/unlock-pad.png")}
                alt=""
                width={110}
                height={88}
                className="arcade-unlock arcade-unlock-pad"
              />
            </div>
            <div className="arcade-stage-floor" aria-hidden="true" />
            <p className="arcade-stage-caption">{bot ? bot.name || selected : selected || "BAKERY RABBIT"}</p>
            {href && (
              <a
                className="arcade-stage-link"
                href={href}
                aria-label={"Open live avatar for " + (bot?.name || selected)}
                data-testid="hero-live-avatar-link"
              >
                <span className="sr-only">Open live avatar</span>
              </a>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
