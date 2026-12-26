import { useEffect, useRef, useState, type ReactNode } from "react";

type ScrollRevealProps = {
  children: ReactNode;
  className?: string;
  delay?: number;
};

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") return true;
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function ScrollReveal({ children, className = "", delay = 0 }: ScrollRevealProps) {
  const [isRevealed, setIsRevealed] = useState<boolean>(
    () => prefersReducedMotion() || typeof IntersectionObserver === "undefined",
  );
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (isRevealed) return;
    const node = ref.current;
    if (!node) return;

    let revealTimer: number | undefined;
    const reveal = () => setIsRevealed(true);

    // Safety fallback so full-page screenshots, crawlers, or tall viewports never leave sections hidden.
    const fallbackTimer = window.setTimeout(reveal, 450 + delay);

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          revealTimer = window.setTimeout(reveal, delay);
          observer.unobserve(entry.target);
        }
      },
      { threshold: 0.05, rootMargin: "0px 0px -20px 0px" },
    );

    observer.observe(node);
    return () => {
      window.clearTimeout(fallbackTimer);
      if (revealTimer !== undefined) window.clearTimeout(revealTimer);
      observer.disconnect();
    };
  }, [delay, isRevealed]);

  return (
    <div
      ref={ref}
      className={`transition-all duration-500 ease-out print:translate-y-0 print:opacity-100 ${
        isRevealed ? "translate-y-0 opacity-100" : "translate-y-4 opacity-0"
      } ${className}`}
    >
      {children}
    </div>
  );
}
