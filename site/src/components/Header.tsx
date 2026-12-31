import { useEffect, useState } from "react";
import { Menu, X } from "lucide-react";
import { bakeryPath, homePath, siteAsset } from "@/lib/utils";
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

const SECTIONS = [
  ["avatar", "Avatar"], ["wardrobe", "Wardrobe"], ["bakery", "Bakery"],
  ["stats", "Stats"], ["leaderboard", "Leaderboard"], ["setup", "Setup"], ["arcade", "Arcade"],
];

export function Header({ library = false }: { library?: boolean }) {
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

  const links = [
    { href: homePath, label: "< Home" },
    ...SECTIONS.map(([id, label]) => ({
      href: bakeryPath + "#/?tab=" + id + (bot ? "&bot=" + encodeURIComponent(bot) : ""),
      label,
    })),
  ];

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
    <header className={"arcade-nav z-50 " + (library ? "relative is-scrolled " : "fixed inset-x-0 top-0 ") + (scrolled || open ? "is-scrolled" : "")}>
      <div className="container mx-auto flex h-16 items-center justify-between gap-4 lg:h-[4.5rem]">
        <a href={library ? homePath : "#top"} className="arcade-logo">
          <img
            src={siteAsset("arcade/llm-cake-logo.webp")}
            alt="LLM Cake"
            width={256}
            height={144}
          />
        </a>

        <button
          type="button"
          className="voxel-press arcade-menu-btn ms-auto grid h-11 w-11 shrink-0 place-items-center"
          data-testid="home-menu-toggle"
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
              items={links.map((link) => ({ key: link.href, ...link }))}
              onSelect={() => setOpen(false)}
            />
          </nav>
        </div>
      )}
    </header>
  );
}
