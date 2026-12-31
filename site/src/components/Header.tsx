import { useEffect, useState } from "react";
import { Menu, X } from "lucide-react";
import { useCake } from "@/context/CakeContext";
import { avatarLibraryPath, bakeryPath, siteAsset } from "@/lib/utils";
import { ArcadeNavItems } from "@/components/ArcadeNavItems";
import { watchNavEscape } from "../../../shared/arcadeNavMenu.js";

function currentBotParam(): string {
  const search = new URLSearchParams(window.location.search);
  const hash = window.location.hash;
  const q = hash.indexOf("?");
  const inner = new URLSearchParams(q >= 0 ? hash.slice(q + 1) : "");
  const bot = (search.get("bot") || search.get("bot_id") || inner.get("bot") || inner.get("bot_id") || "").trim();
  return bot && bot !== "default" && bot !== ":showcase:" ? bot : "";
}

const NAV_LINKS = [
  { href: "#how", label: "How It Works" },
  { href: bakeryPath + "#/?tab=bakery", label: "Bakery" },
  { href: "#rewards", label: "Rewards" },
  { href: "#leaderboard", label: "Leaderboard" },
  { href: avatarLibraryPath, label: "Avatars" },
];

export function Header() {
  const { balanceLabel } = useCake();
  const [scrolled, setScrolled] = useState(false);
  const [open, setOpen] = useState(false);
  const [bot, setBot] = useState(currentBotParam);

  useEffect(() => {
    const sync = () => setBot(currentBotParam());
    window.addEventListener("hashchange", sync);
    window.addEventListener("popstate", sync);
    return () => {
      window.removeEventListener("hashchange", sync);
      window.removeEventListener("popstate", sync);
    };
  }, []);

  const links = NAV_LINKS.map((link) => link.label === "Bakery" && bot
    ? { ...link, href: bakeryPath + "#/?tab=bakery&bot=" + encodeURIComponent(bot) }
    : link);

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

        <div className="hidden items-center gap-5 ms-auto lg:flex">
          <span className="voxel-chip whitespace-nowrap">{balanceLabel}</span>
          <a href={bakeryPath} className="toy-btn arcade-btn-gold py-2 text-sm">
            Get Started
          </a>
        </div>

        <button
          type="button"
          className="voxel-press arcade-menu-btn grid h-11 w-11 shrink-0 place-items-center"
          aria-expanded={open}
          aria-controls="mobile-nav"
          aria-label={open ? "Close menu" : "Open menu"}
          onClick={() => {
              setBot(currentBotParam());
              setOpen((value) => !value);
            }}
        >
          {open ? <X /> : <Menu />}
        </button>
      </div>

      {open && (
        <div id="mobile-nav" className="arcade-mobile-nav">
          <nav className="container mx-auto flex flex-col gap-3 py-4" aria-label="Menu">
            <ArcadeNavItems
              items={[...links, { href: "#docs", label: "Docs" }].map((link) => ({ key: link.href, ...link }))}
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
