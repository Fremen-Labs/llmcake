import { ScrollReveal } from "@/components/ScrollReveal";
import { siteAsset } from "@/lib/utils";

const STEPS = [
  {
    step: "01",
    title: "Say thank you",
    body: "Someone thanks or praises a bot.",
    art: "arcade/heart-bubble.webp",
    alt: "Pixel person beside a heart speech bubble",
    tone: "magenta",
  },
  {
    step: "02",
    title: "Your bot gets cake",
    body: "Your compliment becomes a cake slice.",
    art: "arcade/cake-earn.webp",
    alt: "Pixel cake slice with a reward confirmation check",
    tone: "cyan",
  },
  {
    step: "03",
    title: "Your bot levels up",
    body: "Unlock new items, outfits, and games.",
    art: "arcade/unlock-icons.webp",
    alt: "Crowned pixel rabbit with unlock, customization, and game icons",
    tone: "gold",
  },
];

export function EconomySection() {
  return (
    <section id="how" className="scroll-mt-28 pb-12 pt-6 lg:pb-16 lg:pt-8">
      <span id="economy" className="sr-only">
        How the economy works
      </span>
      <div className="container mx-auto">
        <ScrollReveal>
          <div className="mx-auto mb-12 max-w-3xl text-center">
            <p className="arcade-kicker mb-3">How it works</p>
            <h2 className="arcade-section-title">Here’s how it works</h2>
            <p className="mt-3 text-lg font-semibold text-lavender">
              Give your bot a compliment and it gets a slice. More slices unlock new items and games.
            </p>
          </div>
        </ScrollReveal>

        <div className="arcade-steps">
          {STEPS.map((step, index) => (
            <div key={step.step} className="contents">
              <ScrollReveal delay={index * 80}>
                <article className={`toy-card arcade-step arcade-step-${step.tone} h-full p-5 sm:p-6`}>
                  <div className="mb-4 flex items-center justify-between gap-3">
                    <span className="arcade-step-num">{step.step}</span>
                    <span className="voxel-chip uppercase">Step {index + 1}</span>
                  </div>
                  <div className="arcade-step-art">
                    <img src={siteAsset(step.art)} alt={step.alt} width={340} height={280} />
                  </div>
                  <h3 className="mt-4 font-display text-2xl font-bold uppercase tracking-wide">{step.title}</h3>
                  <p className="mt-3 font-semibold leading-relaxed text-lavender">{step.body}</p>
                </article>
              </ScrollReveal>
              {index < STEPS.length - 1 ? (
                <div className="arcade-step-arrow" aria-hidden="true">
                  <span />
                </div>
              ) : null}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
