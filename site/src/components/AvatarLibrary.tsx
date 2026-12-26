import { useCake } from "@/context/CakeContext";
import { bakeryPath } from "@/lib/utils";

export function AvatarLibrary() {
  const { avatarCharacters, avatarCharacter, pickCharacter, online } = useCake();

  return (
    <div className="bakery-grid min-h-screen overflow-x-hidden text-cocoa">
      <header className="border-b-4 border-cocoa bg-cream">
        <div className="container mx-auto flex h-16 items-center justify-between gap-4 md:h-20">
          <a href="/" className="font-display text-2xl font-bold">
            LLM Cake
          </a>
          <nav className="flex items-center gap-4">
            <a href="/#shop" className="font-display font-semibold hover:text-frosting">
              Shop
            </a>
            <a href={bakeryPath} className="toy-btn bg-frosting py-2 text-base text-white">
              Enter Bakery
            </a>
          </nav>
        </div>
      </header>
      <main className="container mx-auto py-12" data-testid="avatar-library">
        <p className="mb-3 font-display text-sm font-semibold uppercase tracking-wide text-frosting">
          Avatar library
        </p>
        <h1 className="font-display text-3xl font-bold sm:text-4xl">Choose a portrait</h1>
        <p className="mt-3 text-lg font-semibold text-cocoa/80">
          {online ? `${avatarCharacters.length} vendored CC0 characters. Click one to wear it.` : "The bakery API is not reachable."}
        </p>
        <ul className="mt-8 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
          {avatarCharacters.map((row) => (
            <li key={row.id}>
              <button
                type="button"
                data-testid={`avatar-library-${row.id}`}
                onClick={() => pickCharacter(row.id)}
                className={`flex w-full flex-col gap-2 rounded-[1.2rem] border-4 border-cocoa bg-white p-3 text-left shadow-toy-sm ${
                  row.id === avatarCharacter ? "outline outline-4 outline-arcade" : ""
                }`}
              >
                <img
                  alt={row.display_name}
                  className="aspect-square w-full object-contain [image-rendering:pixelated]"
                  src={`/v1/avatar/portraits/${row.id}.png`}
                />
                <span className="font-display text-sm font-bold">{row.display_name}</span>
              </button>
            </li>
          ))}
        </ul>
      </main>
    </div>
  );
}
