import { ScrollReveal } from "@/components/ScrollReveal";

const STAGES = [
  {
    step: "01",
    title: "Verified Work & Kind Words",
    kicker: "Mixing Bowl",
    body: "Compliments award a slice right away. Verified tasks drop Flour, Sugar & Eggs, or Frosting into the Mixing Bowl — staying lean lights the Golden Candle, while runaway loops cut off rewards.",
    extra: (
      <div className="mt-5 flex flex-wrap gap-2">
        {["Flour", "Sugar & Eggs", "Golden Candle"].map((chip) => (
          <span key={chip} className="rounded-full border-3 border-cocoa bg-arcade px-3 py-1 font-display text-sm font-bold">
            {chip}
          </span>
        ))}
      </div>
    ),
  },
  {
    step: "02",
    title: "Daily Slices → Full Cakes",
    kicker: "Pacing Economy",
    body: "Once your bowl hits 3 verified points, bake a Daily Slice. Every 7 slices roll up into 1 Full Cake and raise your Baker Rank from Crumb Rookie to Grand Patissier.",
    extra: (
      <div className="mt-5 flex flex-wrap gap-2">
        {["3 pts → Slice", "7 Slices → Cake", "Rank 1–5"].map((chip) => (
          <span key={chip} className="rounded-full border-3 border-cocoa bg-arcade px-3 py-1 font-display text-sm font-bold">
            {chip}
          </span>
        ))}
      </div>
    ),
  },
  {
    step: "03",
    title: "Wardrobe & Bakery Treats",
    kicker: "Cosmetic Sinks",
    body: "Spend slices across 5 wardrobe categories with live hover Try-On, or activate optional Bakery Treats like Fresh Frosting Refills, Desk Rent, and Hobby Club Dues.",
    extra: (
      <div className="mt-5 flex flex-wrap gap-2">
        {["Try-On", "Wardrobe", "Frosting Refill", "Hobby Club"].map((chip) => (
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
              Verified outcomes and kind words fill the Mixing Bowl. Slices roll up into Full Cakes, Baker Ranks, wardrobe gear, and optional Bakery Treats.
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
