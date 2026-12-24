export function CakeMascot() {
  return (
    <div className="relative mx-auto w-full max-w-[520px]">
      <img
        src={`${import.meta.env.BASE_URL}llm-cake-mascot.gif`}
        alt="Living three-tier birthday cake mascot with strawberry frosting, a golden candle, and floating +50 Cake badges"
        className="animate-bob h-auto w-full"
        width={434}
        height={383}
      />
    </div>
  );
}
