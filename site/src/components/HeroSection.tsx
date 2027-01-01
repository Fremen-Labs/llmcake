import { useCakeMascot } from "@/components/CakeMascot";
import { useCake } from "@/context/CakeContext";
import { bakeryPath, siteAsset } from "@/lib/utils";

const SCENE_PROPS = [
  { id: "logo", src: "arcade/llm-cake-logo.webp", w: 256, h: 144 },
  { id: "cake", src: "arcade/hero/cake.webp", w: 256, h: 188 },
  { id: "soda", src: "arcade/hero/soda.webp", w: 130, h: 191 },
  { id: "crayon", src: "arcade/hero/crayon.webp", w: 143, h: 256 },
  { id: "stick", src: "arcade/hero/stick.webp", w: 121, h: 238 },
  { id: "bunny", src: "arcade/hero/bunny.webp", w: 151, h: 256 },
  { id: "candle", src: "arcade/hero/candle.webp", w: 153, h: 256 },
  { id: "cloud", src: "arcade/hero/cloud.webp", w: 170, h: 155 },
  { id: "slice", src: "arcade/hero/slice.webp", w: 204, h: 241 },
  { id: "cupcake", src: "arcade/hero/cupcake.webp", w: 189, h: 256 },
] as const;

export function HeroSection() {
  const mascot = useCakeMascot();
  const { balanceInfo } = useCake();
  const cakeLabel = balanceInfo.full_cakes === 1 ? "1 CAKE" : `${balanceInfo.full_cakes} CAKES`;

  return (
    <section id="top" className="arcade-hero relative overflow-hidden pb-8 pt-24 md:pt-28 lg:pb-10">
      <div className="container mx-auto">
        <div className="arcade-hero-grid grid items-center gap-8 md:grid-cols-2 md:gap-12 lg:gap-16">
          <div className="text-center md:text-left">
            <p className="arcade-kicker mb-4">Kind words for AI bots</p>
            <h1 className="arcade-headline mb-5">
              Reward your AI bots with cake.
            </h1>
            <p className="mx-auto mb-8 max-w-xl text-lg font-semibold leading-relaxed text-lavender md:mx-0">
              When you genuinely thank or praise your bot, it earns a slice of cake. Slices level it up and unlock outfits, rooms, and arcade games. Kind words earn cake; busywork doesn't.
            </p>
            <div className="flex flex-col items-center gap-4 sm:flex-row md:justify-start">
              <a href={`${bakeryPath}#/setup`} className="toy-btn arcade-btn-gold w-full sm:w-auto">
                Get Started
              </a>
              <a
                href="#how"
                className="toy-btn arcade-btn-cyan w-full sm:w-auto"
                onClick={(e) => {
                  const target = document.getElementById("how");
                  if (!target || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
                  e.preventDefault();
                  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
                  target.scrollIntoView({ behavior: reduce ? "auto" : "smooth", block: "start" });
                  window.history.pushState(null, "", "#how");
                  target.focus({ preventScroll: true });
                }}
              >
                See How It Works
              </a>
            </div>
          </div>

          <div className="arcade-stage">
            <div className="arcade-stage-glow" aria-hidden="true" />
            <p className="arcade-stage-player">PLAYER 1</p>
            <p className="arcade-stage-badge">
              <span>RANK {balanceInfo.baker_rank}</span>
              <span>{balanceInfo.baker_rank_title}</span>
              <span>{cakeLabel}</span>
            </p>
            <div className="arcade-stage-cast">
              <img
                src={siteAsset("arcade/rabbit-hero.png")}
                srcSet={`${siteAsset("arcade/rabbit-hero.png")} 206w, ${siteAsset("arcade/rabbit-hero-2x.png")} 412w`}
                sizes="(min-width: 768px) 206px, 103px"
                alt="Pixel rabbit mascot wearing a gold crown with red jewels and black pixel sunglasses"
                width={206}
                height={302}
                className="arcade-hero-rabbit"
              />

              <div className="arcade-hero-scene" data-testid="hero-scene">
                <span className="hero-burst" aria-hidden="true" />
                {SCENE_PROPS.map((prop) =>
                  prop.id === "cake" ? (
                    mascot.renderCake(
                      <img
                        src={siteAsset(prop.src)}
                        alt=""
                        width={prop.w}
                        height={prop.h}
                        data-hero-prop={prop.id}
                        className="hero-prop hero-prop-cake"
                        draggable={false}
                      />,
                    )
                  ) : (
                    <img
                      key={prop.id}
                      src={siteAsset(prop.src)}
                      alt=""
                      width={prop.w}
                      height={prop.h}
                      data-hero-prop={prop.id}
                      className={"hero-prop hero-prop-" + prop.id}
                    />
                  ),
                )}
                <span className="hero-cube hero-cube-a" aria-hidden="true" />
                <span className="hero-cube hero-cube-b" aria-hidden="true" />
                <span className="hero-cube hero-cube-c" aria-hidden="true" />
                <span className="hero-cube hero-cube-d" aria-hidden="true" />
              </div>
            </div>
            <div className="arcade-stage-floor" aria-hidden="true" />
            <p className="arcade-stage-caption">BAKERY RABBIT</p>
            {mascot.message}
          </div>
        </div>
      </div>
    </section>
  );
}
