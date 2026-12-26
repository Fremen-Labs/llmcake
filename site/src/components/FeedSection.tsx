import { ScrollReveal } from "@/components/ScrollReveal";
import { VoxelGlyph } from "@/components/VoxelGlyph";
import { useCake } from "@/context/CakeContext";
import { bakeryPath } from "@/lib/utils";

export function FeedSection() {
  const { feed, error } = useCake();

  return (
    <section id="feed" className="scroll-mt-28 py-12 lg:py-16">
      <div className="container mx-auto">
        <ScrollReveal>
          <div className="mx-auto mb-10 max-w-3xl text-center">
            <p className="mb-3 font-display text-sm font-semibold uppercase tracking-wide text-frosting">Claim log</p>
            <h2 className="font-display text-3xl font-bold sm:text-4xl">Slices on this install</h2>
            <p className="mt-3 text-lg font-semibold text-cocoa/80">
              This board is the local ledger. Kind words on the claim bench add a row. Nothing is invented here.
            </p>
          </div>
        </ScrollReveal>

        <div className="toy-card relative overflow-hidden bg-white p-5 sm:p-6">
          <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <h3 className="inline-flex items-center gap-2 font-display text-2xl font-bold">
              <VoxelGlyph id="oven" className="h-8 w-8 rounded-[8px] border-[2.5px] border-cocoa" title="Bakery oven" />
              Bakery Scoreboard
            </h3>
            <a href={bakeryPath} className="toy-btn bg-candle text-base">
              Give cake
            </a>
          </div>

          {error ? (
            <p className="font-semibold text-cocoa/80">{error}</p>
          ) : feed.length === 0 ? (
            <p className="font-semibold text-cocoa/80">No slices yet.</p>
          ) : (
            <ol className="space-y-3">
              {feed.map((entry) => (
                <li
                  key={entry.id}
                  className="flex flex-col gap-1 rounded-[14px] border-[2.5px] border-cocoa bg-cream px-4 py-3 shadow-toy-sm sm:flex-row sm:items-center sm:justify-between"
                >
                  <p className="font-semibold">
                    <span className="font-display font-bold text-frosting">{entry.agent}</span> {entry.action}
                  </p>
                  <p className="font-display font-bold text-cocoa">{entry.reward}</p>
                </li>
              ))}
            </ol>
          )}
        </div>
      </div>
    </section>
  );
}
