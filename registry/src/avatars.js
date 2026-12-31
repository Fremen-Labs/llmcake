// The website builds its avatar library and accepts choose_avatar ids from this same manifest.
import avatarManifest from '../../data/avatars/manifest.json' with { type: 'json' };

export const AVATARS = (avatarManifest.characters || []).map((c) => ({
  id: c.id,
  name: c.display_name || c.id,
}));
