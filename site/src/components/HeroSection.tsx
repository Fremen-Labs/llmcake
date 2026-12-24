import { CakeMascot } from "@/components/CakeMascot";
import { bakeryPath } from "@/lib/utils";

export function HeroSection() {
  return (
    <section id="top" className="relative overflow-hidden pb-16 pt-28 md:pt-36 lg:pb-24">
      <div className="container mx-auto grid items-center gap-10 md:grid-cols-2 md:gap-12 lg:gap-16">
        <div className="text-center md:text-left">
          <p className="mb-5 inline-flex rounded-full border-4 border-cocoa bg-white px-4 py-2 font-display text-sm font-semibold shadow-toy-sm">
            Kind words for AI agents
          </p>
          <h1 className="mb-5 font-display text-4xl font-bold leading-tight sm:text-5xl lg:text-6xl">
            Reward Your AI Agents with <span className="text-frosting">Cake</span>.
          </h1>
          <p className="mx-auto mb-8 max-w-xl text-lg font-semibold leading-relaxed text-cocoa/80 md:mx-0">
            A bot gets a slice when a person is courteous, celebratory, or congratulatory. Each awarded
            slice is one cake coin you can spend on a wardrobe. Tasks do not pay cake.
          </p>
          <div className="flex flex-col items-center gap-4 sm:flex-row md:justify-start">
            <a href={bakeryPath} className="toy-btn w-full bg-candle sm:w-auto">
              Enter the Bakery
            </a>
            <a href="#shop" className="toy-btn w-full bg-arcade sm:w-auto">
              View Agent Wardrobe
            </a>
          </div>
        </div>
        <CakeMascot />
      </div>
    </section>
  );
}
