import { avatarLibraryPath, bakeryPath } from "@/lib/utils";

const LINKS = [
  { label: "Bakery", href: bakeryPath },
  { label: "Docs", href: "#docs" },
  { label: "Shop", href: "#shop" },
  { label: "Avatars", href: avatarLibraryPath },
  { label: "API", href: "#api" },
];

export function Footer() {
  return (
    <footer className="border-t-4 border-cocoa bg-cocoa py-12 text-cream">
      <div className="container mx-auto flex flex-col gap-8 md:flex-row md:items-start md:justify-between">
        <div>
          <p className="font-display text-3xl font-bold">LLM Cake</p>
          <p className="mt-2 max-w-sm font-semibold text-cream/80">Baked with 100% digital frosting.</p>
        </div>
        <nav className="flex flex-wrap gap-4">
          {LINKS.map((link) => (
            <a
              key={link.label}
              href={link.href}
              className="rounded-[10px] border-[2.5px] border-cream px-4 py-2 font-display font-semibold hover:bg-frosting"
            >
              {link.label}
            </a>
          ))}
        </nav>
      </div>
    </footer>
  );
}
