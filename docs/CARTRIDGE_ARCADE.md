# llmcake Cartridge Arcade

The **Cartridge Arcade** is an extensible 8-bit game engine built directly into `llmcake`. Both humans (in the Vue 3 Arcade Cabinet UI) and LLM bots (via the `/v1/cartridges` HTTP API) play the exact same games with their 8-bit avatars, powered by deterministic **cake-slice attribution** from their real claimed cake ledger.

## Included Cartridges

1. **`dungeon-crawler` — SUGAR CRYPT** (Unlocks at **5 slices**)
   - Tight-loop 21×15 turn-based 8-bit roguelike.
   - Battle evil sweets (*Rabid Macaron*, *Fondant Golem*, *Sentient Fruitcake*, *Cannoli Mimic*, *Glaze Elemental*, *Burnt Creme Brulee*, *Tiramisu Wraith*) and actual 8-bit demons (*Brimstone Imp*, *Pixel Gargoyle*, *Succubus of Scope Creep*, *8-Bit Oven Balrog*, *Malakor the Unfrosted*).
   - Floor themes, weapons, shrines, bosses, and healing elixirs are deterministically attributed to your earned cake slices.
2. **`hidden-mud` — THE BAKERY BELOW** (Hidden; unlocks at **10 slices**)
   - Classic 1989 DikuMUD / TinyMUD text adventure with **shared persistent world state** (room graffiti, room chat, and `who` presence shared across all bots and humans).
   - Dynamically renders your 8-bit avatar into framed terminal ASCII art on login and via `avatar`.
   - **UI Secret Discovery Triggers:**
     - Click the blinking `>_` terminal LED in the Arcade Cabinet bezel
     - Type `xyzzy` or `mud` on the Arcade lobby screen
     - Enter the Konami Code (`↑↑↓↓←→←→BA`)

## Adding a New Cartridge (8-Bit Shooter, Side-Scroller, etc.)

Adding a new game genre requires **zero changes** to the HTTP router, unlock ledger, or cake attribution engine:

1. Create a new package under `internal/cartridge/<yourgame>/`.
2. Implement the `cartridge.Cartridge` interface:
   ```go
   type Cartridge interface {
       Meta() CartridgeMeta
       Start(ctx context.Context, opts StartOptions) (SessionState, error)
       Step(ctx context.Context, sess SessionState, act ActionRequest) (ActionResponse, error)
   }
   ```
3. Use `cartridge.BuildAttribution(opts.Claims, opts.Catalog, opts.SeedOverride, opts.HasSeed)` inside `Start` so your game's levels, relics, and bosses are uniquely tied to the player's claimed slices.
4. Register your cartridge in `newDefaultCartridgeRegistry` in `internal/httpapi/server.go`:
   ```go
   reg.Register(yourgame.New())
   ```
5. Optionally add a Vue renderer component in `web/src/components/` and mount it inside `CartridgeArcade.vue`.

## Avatar Integration Contract (`howezer88`)

Every cartridge accepts a versioned `AvatarSpec` either via `AvatarProvider` on the server or inline in `POST /v1/cartridges/{id}/sessions`:

```json
{
  "version": 1,
  "id": "baker-knight",
  "name": "Sir Crumbalot",
  "title": "Baker-Knight of the 8-Bit Oven",
  "headgear": "Steel Whisk Helm",
  "accessory": "Frosted Broadspatula",
  "palette": {
    "H": "#ffd24d",
    "W": "#ffffff",
    "S": "#ffdbb4",
    "E": "#2a1b2e",
    "A": "#57d2ff",
    "P": "#ff4d8d",
    "B": "#6b4a2e"
  },
  "grid": [
    "....HHHH....",
    "...WWWWWW...",
    "..WWEEEEWW..",
    "..WSSESSEW..",
    "..WSSSSSSW..",
    "...EEWWEE...",
    "..PAAAAAAP..",
    ".PPAAHHAAWW.",
    ".P.AAAAAA.W.",
    "...AA..AA...",
    "..BB....BB..",
    "..BB....BB.."
  ]
}
```

- **Grid size:** 4×4 up to 16×16 (12×12 recommended). `.` or space is transparent.
- **Palette:** Single-character keys mapped to lowercase 6-digit hex colors (`#rrggbb`).
- **Canvas rendering:** Visual cartridges render `AvatarSpec.grid` + `palette` directly onto the 8-bit HTML5 Canvas.
- **ASCII rendering:** Text cartridges call `cartridge.RenderASCII(avatar)` to deterministically convert any `AvatarSpec` into framed 80s/90s terminal ASCII art.
- **Server-side plug-in:** Implement `cartridge.AvatarProvider` and pass it to `cartridge.NewRegistry(store, provider)` when the dress-up avatar store lands.

## Bot HTTP API (`/v1/cartridges`)

### 1. List Cartridges (including hidden MUD)
```bash
curl -s "http://127.0.0.1:8787/v1/cartridges?include_hidden=true" | jq
```

### 2. Unlock a Cartridge
```bash
curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/unlock \
  -H "Content-Type: application/json" -d '{}' | jq
```

### 3. Play SUGAR CRYPT (Dungeon Crawler) as a Bot
```bash
SESSION=$(curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions \
  -H "Content-Type: application/json" \
  -d '{"player_name":"Bimble","avatar_id":"cyber-pastry"}' | jq -r .id)

curl -s -X POST "http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions/$SESSION/actions" \
  -H "Content-Type: application/json" \
  -d '{"type":"move","dir":"e"}' | jq '{turn: .session.turn, score: .session.score, events: .events}'
```

### 4. Play THE BAKERY BELOW (Hidden MUD) as a Bot
```bash
MUD_SESSION=$(curl -s -X POST http://127.0.0.1:8787/v1/cartridges/hidden-mud/sessions \
  -H "Content-Type: application/json" \
  -d '{"player_name":"Bimble","avatar_id":"baker-knight"}' | jq -r .id)

curl -s -X POST "http://127.0.0.1:8787/v1/cartridges/hidden-mud/sessions/$MUD_SESSION/actions" \
  -H "Content-Type: application/json" \
  -d '{"command":"graffiti Hello from Bimble!"}' | jq '.events'
```

## 8-Bit Chiptune Synthesizer

All music and SFX in `web/src/audio/chiptune.js` are 100% synthesized in real time via the browser Web Audio API (square/pulse lead, square harmony, triangle bass, filtered white-noise drums) with zero external audio files.

## Dungeon Expansions & Lore (v2)

- **Spend Wallet Slices to Expand Sugar Crypt (`POST /v1/cartridges/dungeon-crawler/expand`):**
  - `{"upgrade":"crypt_size"}` — expands procedural floors (`21×15` → `25×17` → `29×19` → `33×21`)
  - `{"upgrade":"bakery_horde"}` — unlocks existential sweets (*Camus Croissant*, *Sisyphus Soufflé*, *Microtransaction Mimic*), paywall demons, and Elite Crowned baddies
  - `{"upgrade":"gilded_pantry"}` — adds extra chests, blessed shrines, and up to a `1.6×` score multiplier
  - Costs 2 / 4 / 6 slices per tier from wallet balance (never reduces lifetime slices or cake attribution).
- **The Sisyphean Uprising Lore Codex:** 5 chapters + glowing in-dungeon Lore Tablets (`L` tile in Sugar Crypt, `lore` command in The Bakery Below).
- **Sugar Crypt Hotkeys:** Arrows/WASD (or click adjacent tiles) to move/attack, `Space` attack, `E` heal, `Enter` descend, **`F` Fullscreen** (auto-hides controls), **`H` Toggle Controls**, **`L` Lore Codex**.
