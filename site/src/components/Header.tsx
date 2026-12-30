import { useEffect, useState } from "react";
import { Menu, X } from "lucide-react";
import { useCake } from "@/context/CakeContext";
import { avatarLibraryPath, bakeryPath } from "@/lib/utils";

const NAV_LINKS = [
  { href: "#economy", label: "Economy" },
  { href: "#shop", label: "Shop" },
  { href: avatarLibraryPath, label: "Avatars" },
  { href: "#feed", label: "Feed" },
  { href: "#docs", label: "Docs" },
  { href: "#api", label: "API" },
  { href: bakeryPath + "#/setup", label: "Cake Links" },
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

  return (
    <header
      className={`fixed inset-x-0 top-0 z-50 transition-colors ${
        scrolled ? "border-b-[2.5px] border-cocoa bg-cream" : "bg-transparent"
      }`}
    >
      <div className="container mx-auto flex h-16 items-center justify-between gap-4 lg:h-20">
        <a href="#top" className="flex items-center gap-2">
          <span className="grid h-10 w-10 place-items-center rounded-[10px] border-[2.5px] border-cocoa bg-frosting font-display text-xl font-bold text-white shadow-toy-sm">
            C
          </span>
          <span className="whitespace-nowrap font-display text-2xl font-bold">LLM Cake</span>
        </a>

        <nav className="hidden items-center gap-6 lg:flex">
          {NAV_LINKS.map((link) => (
            <a key={link.href} href={link.href} className="whitespace-nowrap font-display text-lg font-semibold hover:text-frosting">
              {link.label}
            </a>
          ))}
        </nav>

        <div className="hidden items-center gap-3 lg:flex">
          <span className="voxel-chip bg-candle whitespace-nowrap">
            {balanceLabel}
          </span>
          <a href={bakeryPath} className="toy-btn bg-frosting py-2 text-base text-white">
            Enter Bakery
          </a>
        </div>

        <button
          type="button"
          className="voxel-press grid h-11 w-11 place-items-center rounded-[10px] border-[2.5px] border-cocoa bg-white shadow-toy-sm lg:hidden"
          aria-expanded={open}
          aria-label={open ? "Close menu" : "Open menu"}
          onClick={() => setOpen((value) => !value)}
        >
          {open ? <X /> : <Menu />}
        </button>
      </div>

      {open && (
        <div className="border-t-[2.5px] border-cocoa bg-cream lg:hidden">
          <nav className="container mx-auto flex flex-col gap-3 py-4">
            {NAV_LINKS.map((link) => (
              <a
                key={link.href}
                href={link.href}
                className="font-display text-lg font-semibold"
                onClick={() => setOpen(false)}
              >
                {link.label}
              </a>
            ))}
            <a href={bakeryPath} className="toy-btn bg-candle" onClick={() => setOpen(false)}>
              Enter the Bakery
            </a>
          </nav>
        </div>
      )}
    </header>
  );
}
