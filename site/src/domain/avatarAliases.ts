// Generated from data/avatar_aliases.json. Legacy avatar ids (the old -voxel names) resolve to current ids.
export const AVATAR_ALIASES: Record<string, string> = {
  "alien-skeleton-voxel": "alien-skeleton",
  "ban-hammer-dude-voxel": "ban-hammer-dude",
  "bubble-boi-voxel": "bubble-boi",
  "captain-lantern-voxel": "captain-lantern",
  "conehead-being-voxel": "conehead-being",
  "cool-baguette-voxel": "cool-baguette",
  "cool-barrel-voxel": "cool-barrel",
  "cool-egg-voxel": "cool-egg",
  "cool-plunger-voxel": "cool-plunger",
  "cool-polygonal-mind-voxel": "cool-polygonal-mind",
  "cool-taco-voxel": "cool-taco",
  "cosmic-dweller-voxel": "cosmic-dweller",
  "cosmic-person-voxel": "cosmic-person",
  "cylinder-head-voxel": "cylinder-head",
  "egg-boy-voxel": "egg-boy",
  "eye-cleric-voxel": "eye-cleric",
  "eye-fighter-voxel": "eye-fighter",
  "eye-summoner-voxel": "eye-summoner",
  "eye-wizard-voxel": "eye-wizard",
  "falcon-dude-voxel": "falcon-dude",
  "hourglass-person-voxel": "hourglass-person",
  "lup-lup-voxel": "lup-lup",
  "moon-girl-voxel": "moon-girl",
  "mowchok-voxel": "mowchok",
  "mr-zurb-zurb-voxel": "mr-zurb-zurb",
  "salty-salt-voxel": "salty-salt",
  "slim-ringo-voxel": "slim-ringo",
  "slug-person-voxel": "slug-person",
  "sr-stickbug-voxel": "sr-stickbug",
  "witch-voxel": "witch",
  "wonkerls-voxel": "wonkerls"
};

export function canonicalAvatarId(id: string): string {
  if (!id) return id;
  return AVATAR_ALIASES[id] || id;
}
