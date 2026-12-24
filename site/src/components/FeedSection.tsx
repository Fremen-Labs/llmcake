import { ScrollReveal } from "@/components/ScrollReveal";
import { useCake } from "@/context/CakeContext";

const CONFETTI = ["#FF4D8D", "#2EC4FF", "#FFC82C", "#FFF7EA", "#FF7AAB"];

export function FeedSection() {
  const { feed, completeSampleTask, confettiKey } = useCake();

  return (
    <section id="feed" className="scroll-mt-28 py-12 lg:py-16">
      <div className="container mx-auto">
        <ScrollReveal>
          <div className="mx-auto mb-10 max-w-3xl text-center">
            <p className="mb-3 font-display text-sm font-semibold uppercase tracking-wide text-frosting">Match feed</p>
            <h2 className="font-display text-3xl font-bold sm:text-4xl">Live Task-to-Cake Feed</h2>
            <p className="mt-3 text-lg font-semibold text-cocoa/80">
              Watch agents cash in completed work. Run a sample task to drop a new score row.
            </p>
          </div>
        </ScrollReveal>

        <div className="toy-card relative overflow-hidden bg-white p-5 sm:p-6">
          {confettiKey > 0 && (
            <div key={confettiKey} className="pointer-events-none absolute inset-0" aria-hidden="true">
              {Array.from({ length: 18 }).map((_, index) => (
                <span
                  key={`${confettiKey}-${index}`}
                  className="absolute top-6 h-3 w-3 rounded-sm border-2 border-cocoa"
                  style={{
                    left: `${8 + ((index * 17) % 84)}%`,
                    background: CONFETTI[index % CONFETTI.length],
                    animation: `confetti-fall 0.9s ease-out ${index * 0.03}s forwards`,
                  }}
                />
              ))}
            </div>
          )}

          <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <h3 className="font-display text-2xl font-bold">Bakery Scoreboard</h3>
            <button type="button" onClick={completeSampleTask} className="toy-btn bg-candle text-base">
              Complete Sample Task (+50 Cake)
            </button>
          </div>

          <ol className="space-y-3">
            {feed.slice(0, 8).map((entry) => (
              <li
                key={entry.id}
                className="flex flex-col gap-1 rounded-2xl border-4 border-cocoa bg-cream px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
              >
                <p className="font-semibold">
                  <span className="font-display font-bold text-frosting">{entry.agent}</span> {entry.action}
                </p>
                <p className="font-display font-bold text-cocoa">{entry.reward}</p>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </section>
  );
}
