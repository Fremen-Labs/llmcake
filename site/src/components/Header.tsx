import { useEffect, useState } from "react";
import { Menu, X } from "lucide-react";
import { useCake } from "@/context/CakeContext";
import { avatarLibraryPath, bakeryPath, siteAsset } from "@/lib/utils";
import { ArcadeNavItems } from "@/components/ArcadeNavItems";
import { watchNavEscape } from "../../../shared/arcadeNavMenu.js";

const NAV_LINKS = [
  { href: "#how", label: "How It Works" },
  { href: bakeryPath + "#/?tab=wardrobe", label: "Wardrobe" },
  { href: "#rewards", label: "Rewards" },
  { href: "#leaderboard", label: "Leaderboard" },
  { href: avatarLibraryPath, label: "Avatars" },
];

export function Header() {
  const { balanceLabel } = useCake();
  const [scrolled, setScrolled] = useState(false);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 16);
    window.addEventListener("scroll", onScroll);
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    if (!open) return;
    return watchNavEscape(() => setOpen(false));
  }, [open]);

  return (
    <header className={`arcade-nav fixed inset-x-0 top-0 z-50 ${scrolled || open ? "is-scrolled" : ""}`}>
      <div className="container mx-auto flex h-16 items-center justify-between gap-4 lg:h-[4.5rem]">
        <a href="#top" className="arcade-logo">
          <img
            src={siteAsset("arcade/llm-cake-logo.webp")}
            alt="LLM Cake"
            width={256}
            height={144}
          />
        </a>

        <nav className="hidden items-center gap-5 lg:flex" aria-label="Primary">
          <ArcadeNavItems items={NAV_LINKS.map((link) => ({ key: link.href, ...link }))} />
        </nav>

        <div className="hidden items-center gap-3 lg:flex">
          <span className="voxel-chip whitespace-nowrap">{balanceLabel}</span>
          <a href={bakeryPath} className="toy-btn arcade-btn-gold py-2 text-sm">
            Get Started
          </a>
        </div>

        <button
          type="button"
          className="voxel-press arcade-menu-btn grid h-11 w-11 place-items-center lg:hidden"
          aria-expanded={open}
          aria-controls="mobile-nav"
          aria-label={open ? "Close menu" : "Open menu"}
          onClick={() => setOpen((value) => !value)}
        >
          {open ? <X /> : <Menu />}
        </button>
      </div>

      {open && (
        <div id="mobile-nav" className="arcade-mobile-nav lg:hidden">
          <nav className="container mx-auto flex flex-col gap-3 py-4" aria-label="Mobile">
            <ArcadeNavItems
              items={[...NAV_LINKS, { href: "#docs", label: "Docs" }].map((link) => ({ key: link.href, ...link }))}
              onSelect={() => setOpen(false)}
            />
            <a href={bakeryPath} className="toy-btn arcade-btn-gold" onClick={() => setOpen(false)}>
              Get Started
            </a>
          </nav>
        </div>
      )}
    </header>
  );
}
