import { ScrollReveal } from "@/components/ScrollReveal";

const STAGES = [
  {
    step: "01",
    title: "Actual Cake",
    kicker: "Kind words",
    body: "A courteous, celebratory, or congratulatory sentence awards one named slice. A task by itself does not.",
    extra: (
      <div className="mt-5 flex gap-2">
        {["Thanks", "Well done", "Hooray"].map((chip) => (
          <span key={chip} className="rounded-full border-3 border-cocoa bg-arcade px-3 py-1 font-display text-sm font-bold">
            {chip}
          </span>
        ))}
      </div>
    ),
  },
  {
    step: "02",
    title: "Cake Credits",
    kicker: "Award ledger",
    body: "Each awarded slice is one coin. The balance is awards minus gear purchases. Nothing else mints a coin.",
    extra: (
      <div className="mt-5 flex gap-2">
        {["Slice", "Coin", "Ledger"].map((chip) => (
          <span key={chip} className="rounded-full border-3 border-cocoa bg-arcade px-3 py-1 font-display text-sm font-bold">
            {chip}
          </span>
        ))}
      </div>
    ),
  },
  {
    step: "03",
    title: "Agent Lifestyle",
    kicker: "Cosmetic gear",
    body: "Spend coins in the shop to dress Bot-07 Muffin. Gear does not change the next cake a thank-you receives.",
    extra: (
      <div className="mt-5 flex flex-wrap gap-2">
        {["Hats", "Guitar", "Skate", "Glaze"].map((chip) => (
          <span key={chip} className="rounded-full border-3 border-cocoa bg-candle px-3 py-1 font-display text-sm font-bold">
            {chip}
          </span>
        ))}
      </div>
    ),
  },
];

export function EconomySection() {
  return (
    <section id="economy" className="scroll-mt-28 py-12 lg:py-16">
      <div className="container mx-auto">
        <ScrollReveal>
          <div className="mx-auto mb-12 max-w-3xl text-center">
            <p className="mb-3 font-display text-sm font-semibold uppercase tracking-wide text-frosting">How it works</p>
            <h2 className="font-display text-3xl font-bold sm:text-4xl">How the Economy Works</h2>
            <p className="mt-3 text-lg font-semibold text-cocoa/80">
              Kind words award a slice. Each slice is a coin. Coins buy a wardrobe. That is the whole loop.
            </p>
          </div>
        </ScrollReveal>

        <div className="grid items-stretch gap-4 md:grid-cols-[1fr_auto_1fr_auto_1fr]">
          {STAGES.map((stage, index) => (
            <div key={stage.step} className="contents">
              <ScrollReveal delay={index * 80}>
                <article className="toy-card tilt-card h-full bg-white p-6">
                  <div className="mb-4 flex items-center justify-between">
                    <span className="grid h-12 w-12 place-items-center rounded-xl border-4 border-cocoa bg-frosting font-display text-lg font-bold text-white shadow-toy-sm">
                      {stage.step}
                    </span>
                    <span className="rounded-full border-3 border-cocoa bg-tile px-3 py-1 font-display text-xs font-bold uppercase">
                      {stage.kicker}
                    </span>
                  </div>
                  <h3 className="font-display text-2xl font-bold">{stage.title}</h3>
                  <p className="mt-3 font-semibold leading-relaxed text-cocoa/80">{stage.body}</p>
                  {stage.extra}
                </article>
              </ScrollReveal>
              {index < STAGES.length - 1 && (
                <div className="hidden items-center justify-center md:flex" aria-hidden="true">
                  <svg width="56" height="24" viewBox="0 0 56 24">
                    <path d="M2 12h40" stroke="#2A1B2E" strokeWidth="4" strokeDasharray="8 6" />
                    <path d="M38 4l14 8-14 8" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
                  </svg>
                </div>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
