import { overlaysFromManifest } from "@/assets/gear/catalog";
import { AgentAvatar } from "@/components/AgentAvatar";
import { VoxelGlyph } from "@/components/VoxelGlyph";
import { useCake } from "@/context/CakeContext";

export function AgentPreview() {
  const { equipped, balanceInfo, balanceLabel, items, gearManifest, wishlistId, pinWishlist, toggleItem, online, avatarKey, avatarCharacters, avatarCharacter, pickCharacter, confettiKey, treatIds } = useCake();
  const currentAvatar = avatarCharacters.find((row) => row.id === avatarCharacter);
  const catalog = items;
  const unowned = catalog.filter((it) => !it.owned);
  const target = (wishlistId ? unowned.find((it) => it.id === wishlistId) : undefined) ?? unowned[0] ?? null;
  const pct = target && target.price > 0 ? Math.min(100, Math.round((balanceInfo.balance / target.price) * 100)) : 100;
  const remaining = target ? Math.max(0, target.price - balanceInfo.balance) : 0;
  const slots = Array.from({ length: balanceInfo.slices_per_cake || 7 }, (_, i) => i < balanceInfo.cake_progress);
  const equippedIds = [...equipped];
  const gearItems = overlaysFromManifest(equippedIds, gearManifest);

  return (
    <aside className="toy-card w-full overflow-hidden bg-cream p-5 sm:p-6">
      <div className="mb-3 flex flex-wrap items-start justify-between gap-2">
        <div>
          <p className="font-display text-xs font-bold uppercase tracking-wide text-frosting">
            Live avatar example
          </p>
          <h3 className="font-display text-2xl font-bold">
            {currentAvatar?.display_name ?? "Bakery Stage"}
          </h3>
        </div>
        <div className="voxel-chip bg-candle">{balanceLabel}</div>
      </div>

      <div className="mb-3 flex flex-wrap gap-2">
        <span className="voxel-chip bg-frosting text-white">
          Rank {balanceInfo.baker_rank} · {balanceInfo.baker_rank_title}
        </span>
        <span className="voxel-chip bg-white">
          <VoxelGlyph id="slice" className="h-4 w-4" />
          {balanceInfo.balance} slices
        </span>
        <span className="voxel-chip bg-tile">
          <VoxelGlyph id="cake" className="h-4 w-4" />
          {balanceInfo.full_cakes} {balanceInfo.full_cakes === 1 ? "cake" : "cakes"}
        </span>
      </div>

      <div className="avatar-stage mb-4">
        <div className="voxel-pedestal" aria-hidden="true">
          <span className="voxel-pedestal-top" />
          <span className="voxel-pedestal-front" />
          <span className="voxel-pedestal-side" />
        </div>
        <div className="voxel-contact" aria-hidden="true" />
        {online && avatarCharacter ? (
          <AgentAvatar
            anchorOffsets={currentAvatar?.anchor_offsets}
            animations={currentAvatar?.animations}
            bounds={currentAvatar?.bounds}
            boundsSource={currentAvatar?.bounds_source}
            cacheKey={avatarKey}
            celebrateToken={confettiKey}
            character={avatarCharacter}
            className="agent-avatar-sprite mx-auto h-72 w-72 sm:h-80 sm:w-80"
            equippedIds={equippedIds}
            gearItems={gearItems}
            treatIds={treatIds}
          />
        ) : (
          <p className="relative z-[1] mb-6 font-display text-sm font-bold">Avatar offline</p>
        )}
      </div>

      {online ? (
        <div className="mb-4">
          {avatarCharacters.length ? (
            <label className="flex flex-col gap-1 text-sm font-bold">
              Character
              <select
                className="voxel-press rounded-[14px] border-[2.5px] border-cocoa bg-white px-2 py-1 shadow-toy-sm"
                data-testid="avatar-character"
                value={avatarCharacter}
                onChange={(event) => pickCharacter(event.target.value)}
              >
                {avatarCharacters.map((row) => (
                  <option key={row.id} value={row.id}>
                    {row.display_name}
                  </option>
                ))}
              </select>
            </label>
          ) : null}
          <a
            className="mt-3 inline-block text-sm font-bold underline"
            data-testid="avatar-library-link"
            href="/avatars"
          >
            Browse avatar library
          </a>
          <a
            className="mt-2 block text-sm font-bold underline"
            data-testid="live-avatar-link"
            href="/app/avatar"
          >
            Open live avatar
          </a>
        </div>
      ) : null}

      <div className="mb-4 rounded-[14px] border-[2.5px] border-cocoa bg-white p-3.5 shadow-toy-sm">
        <div className="mb-2 flex items-center justify-between text-xs font-bold uppercase">
          <span className="inline-flex items-center gap-1.5 font-display text-frosting">
            <VoxelGlyph id="bowl" className="h-5 w-5" />
            Mixing Bowl · Next Full Cake
          </span>
          <span className="font-display">{balanceInfo.cake_progress}/{balanceInfo.slices_per_cake} slices</span>
        </div>
        <div className="grid grid-cols-7 gap-1.5">
          {slots.map((filled, idx) => (
            <span
              key={idx}
              className={`grid h-8 place-items-center rounded-[8px] border-[2.5px] border-cocoa font-display text-xs font-bold ${
                filled ? "bg-frosting text-white" : "bg-cream text-cocoa/50"
              }`}
            >
              {filled ? <VoxelGlyph id="slice" className="h-5 w-5" /> : idx + 1}
            </span>
          ))}
        </div>
      </div>

      {target && (
        <div className="mb-4 rounded-[14px] border-[2.5px] border-cocoa bg-white p-3.5 shadow-toy-sm">
          <div className="mb-1 flex items-center justify-between gap-2">
            <span className="font-display text-xs font-bold uppercase text-frosting">Pinned Wishlist</span>
            {wishlistId && (
              <button
                type="button"
                onClick={() => pinWishlist("")}
                className="font-display text-xs font-bold underline"
              >
                Unpin
              </button>
            )}
          </div>
          <div className="mb-2 flex items-center gap-2">
            <VoxelGlyph id={target.id} className="h-10 w-10 rounded-[8px] border-[2.5px] border-cocoa" title={target.name} />
            <div>
              <p className="font-display text-base font-bold">{target.name}</p>
              <p className="text-xs font-semibold text-cocoa/75">
                {Math.min(balanceInfo.balance, target.price)}/{target.price} slices
                {remaining > 0 ? ` — ${remaining} left` : balanceInfo.baker_rank < target.min_rank ? ` — Needs Rank ${target.min_rank}` : " — Ready!"}
              </p>
            </div>
          </div>
          <div className="h-4 overflow-hidden rounded-[8px] border-[2.5px] border-cocoa bg-cream">
            <div
              className="h-full bg-candle"
              style={{ width: `${pct}%` }}
            />
          </div>
        </div>
      )}

      <ul className="flex flex-wrap gap-2">
        {equippedIds.length === 0 ? (
          <li className="voxel-chip bg-tile">No gear equipped</li>
        ) : (
          equippedIds.map((id) => {
            const item = catalog.find((row) => row.id === id);
            return (
              <li key={id}>
                <button
                  type="button"
                  className="voxel-chip voxel-press bg-white"
                  onClick={() => item && toggleItem(item)}
                >
                  <VoxelGlyph id={id} className="h-4 w-4" />
                  {item?.name ?? id}
                </button>
              </li>
            );
          })
        )}
      </ul>
    </aside>
  );
}
