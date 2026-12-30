package dungeon

import (
	"math"
	"strings"
)

// Difficulty tiers for SUGAR CRYPT. Burnt Batch is the secret permadeath tier
// unlocked by the iddqd/idkfa cheat (hardcore: true).
const (
	DifficultyCasual    = "casual"
	DifficultyStandard  = "standard"
	DifficultyNightmare = "nightmare"
	DifficultyBurnt     = "burnt_batch"

	balanceVersion = 8
)

// NormalizeDifficulty maps user input to a canonical tier. Hardcore always wins
// and selects Burnt Batch. Unknown or empty values fall back to Standard.
func NormalizeDifficulty(d string, hardcore bool) string {
	if hardcore {
		return DifficultyBurnt
	}
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(d, "-", "_"))) {
	case DifficultyCasual:
		return DifficultyCasual
	case DifficultyNightmare:
		return DifficultyNightmare
	case DifficultyBurnt, "burnt", "hardcore":
		return DifficultyBurnt
	default:
		return DifficultyStandard
	}
}

// ValidDifficulty reports whether d is empty or a recognized tier name.
func ValidDifficulty(d string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(d, "-", "_"))) {
	case "", DifficultyCasual, DifficultyStandard, DifficultyNightmare, DifficultyBurnt, "burnt", "hardcore":
		return true
	}
	return false
}

type difficultyMods struct {
	hp, atk, hazard, score float64
	label                  string
}

func modsFor(diff string) difficultyMods {
	switch diff {
	case DifficultyCasual:
		return difficultyMods{hp: 0.82, atk: 0.76, hazard: 0.70, score: 0.75, label: "CASUAL"}
	case DifficultyNightmare:
		return difficultyMods{hp: 1.28, atk: 1.24, hazard: 1.20, score: 1.5, label: "NIGHTMARE"}
	case DifficultyBurnt:
		return difficultyMods{hp: 1.55, atk: 1.50, hazard: 1.35, score: 2.0, label: "BURNT BATCH"}
	default:
		return difficultyMods{hp: 1, atk: 1, hazard: 1, score: 1, label: "STANDARD"}
	}
}

// DifficultyLabel returns the short uppercase label for a tier.
func DifficultyLabel(diff string) string { return modsFor(NormalizeDifficulty(diff, false)).label }

func scoreMultiplierFor(pantryTier int, diff string) float64 {
	return multiplierForTier(pantryTier) * modsFor(diff).score
}

// Gentle Standard-only tuning. The 1x score multiplier remains unchanged.
// Damage is reduced after armor so small early hits are eased as well.
const (
	standardEnemyDamagePercent = 88
	standardTrapDamagePercent  = 85
	standardWraithFirePercent  = 85
)

func isStandardRun(st *State) bool {
	return !st.Hardcore && NormalizeDifficulty(st.Difficulty, false) == DifficultyStandard
}

// easeStandardDamage carries fractional reductions between hits. The saved
// remainder is offset by 50 hundredths so its default zero value starts at the
// nearest-rounding midpoint. It consumes no random numbers, and every hit
// still deals at least 1 damage.
func easeStandardDamage(st *State, dmg, percent int) int {
	if dmg <= 0 || !isStandardRun(st) {
		return dmg
	}
	carry := (st.Player.EaseRemainder + 50) % 100
	total := carry + dmg*(100-percent)
	saved := min(total/100, dmg-1)
	st.Player.EaseRemainder = (total%100 + 50) % 100
	return dmg - saved
}

// depthEnemyHP is the baseline normal-enemy HP curve: gentle on Floors 1-3,
// steady through Floor 9, then nonlinear from Floor 10 onward.
func depthEnemyHP(floor int) float64 {
	f := float64(max(0, floor-1))
	hp := 13 + 4.0*f
	if floor > 3 {
		hp += 1.2 * math.Pow(float64(floor-3), 1.5)
	}
	if floor > 9 {
		hp += 1.8 * math.Pow(float64(floor-9), 1.42)
	}
	return hp
}

// depthEnemyATK is the baseline normal-enemy ATK curve.
func depthEnemyATK(floor int) float64 {
	f := float64(max(0, floor-1))
	a := 4.5 + 0.9*f
	if floor > 4 {
		a += 0.5 * math.Pow(float64(floor-4), 1.2)
	}
	if floor > 10 {
		a += 0.45 * math.Pow(float64(floor-10), 1.15)
	}
	return a
}

// sharperRamp adds a small extra depth multiplier on the harder tiers.
func sharperRamp(diff string, floor int) float64 {
	deep := float64(max(0, floor-5))
	switch diff {
	case DifficultyNightmare:
		return 1 + 0.003*deep
	case DifficultyBurnt:
		return 1 + 0.005*deep
	case DifficultyCasual:
		return 1 - 0.0015*deep
	}
	return 1
}

func templateFactor(base, center int, lo, hi float64) float64 {
	f := 1 + float64(base-center)/float64(center*3)
	return math.Max(lo, math.Min(hi, f))
}

func roundStat(v float64) int { return max(1, int(math.Round(v))) }

// scaledEnemyStats returns HP, ATK, DEF for a normal enemy template.
func scaledEnemyStats(tmpl enemyTemplate, floor int, diff string, elite bool) (int, int, int) {
	m := modsFor(diff)
	ramp := sharperRamp(diff, floor)
	hp := depthEnemyHP(floor) * templateFactor(tmpl.hp, 17, 0.88, 1.25) * m.hp * ramp
	atk := depthEnemyATK(floor) * templateFactor(tmpl.atk, 6, 0.90, 1.18) * m.atk * ramp
	def := float64(tmpl.def)/3 + float64(floor)/4
	if floor > 10 {
		def += float64(floor-10) / 6
	}
	if elite {
		hp *= 1.25
		atk *= 1.12
		def += 2
	}
	return roundStat(hp), roundStat(atk), max(0, int(math.Round(def)))
}

// scaledBossStats returns HP, ATK, DEF for a floor boss.
func scaledBossStats(floor int, diff string) (int, int, int) {
	m := modsFor(diff)
	ramp := sharperRamp(diff, floor)
	hp := depthEnemyHP(floor) * 2.4 * m.hp * ramp
	atk := depthEnemyATK(floor) * 1.25 * m.atk * ramp
	def := 2 + float64(floor)/3
	return roundStat(hp), roundStat(atk), int(math.Round(def))
}

// incomingDamage computes damage dealt to the player by an enemy strike.
// Armor uses a diminishing percentage curve, and a floor of ~24-28% of the
// enemy's raw attack guarantees enemies never collapse to 1-damage chip hits.
func incomingDamage(enemyATK, playerDEF, floor int, pierce bool, roll int) int {
	raw := float64(enemyATK + roll)
	effDEF := float64(max(0, playerDEF))
	if pierce {
		effDEF *= 0.65
	}
	reduced := raw * 30.0 / (30.0 + effDEF)
	minFrac := 0.24
	if floor >= 15 {
		minFrac = 0.28
	}
	dmg := math.Max(reduced, raw*minFrac)
	out := int(math.Round(dmg))
	if need := int(math.Ceil(float64(enemyATK) * 0.20)); out < need {
		out = need
	}
	return max(1, out)
}

// hazardDamage returns bounded, difficulty-scaled hazard damage as a modest
// share of Max HP so hazards stay positional rather than the main threat.
func hazardDamage(kind string, maxHP, burnResist int, diff string) int {
	var d float64
	switch kind {
	case "vent":
		d = math.Max(2, float64(maxHP)*0.06) - float64(burnResist)/2
	case "mire":
		d = math.Max(1, float64(maxHP)*0.03)
	default: // trap
		d = math.Max(2, float64(maxHP)*0.08) - float64(burnResist)/2
	}
	d *= modsFor(diff).hazard
	return max(1, int(math.Round(d)))
}

// forgeBonus returns diminishing Relic Forge gains for the n-th forge use (0-based).
// Totals are capped at +8 ATK / +4 DEF across a run.
func forgeBonus(uses int) (int, int) {
	switch {
	case uses < 2:
		return 2, 1
	case uses < 4:
		return 1, 1
	case uses < 6:
		return 1, 0
	default:
		return 0, 0
	}
}

const temperCap = 3

func rarityRank(r string) int {
	switch r {
	case "legendary":
		return 4
	case "rare":
		return 3
	case "magic":
		return 2
	case "common":
		return 1
	}
	return 0
}

// normalizeGear migrates legacy saved players (no slot tracking) and keeps the
// slot bonuses consistent. Legacy snowballed stats are clamped to a legitimate
// ceiling derived from level and bounded tempering.
func normalizeGear(p *Player) {
	if p.GearTracked {
		return
	}
	slotATK := p.EquippedWeapon.ATK
	if slotATK <= 0 {
		slotATK = max(1, p.ATK)
	}
	slotDEF := p.EquippedArmor.DEF
	p.WeaponBonus = slotATK
	p.ArmorBonus = slotDEF
	levelATK := 2 * max(0, p.Level-1)
	levelDEF := max(0, p.Level/2)
	legitATK := slotATK + levelATK + 8 + temperCap
	if p.ATK > legitATK {
		p.ATK = legitATK
	}
	if p.ATK < slotATK {
		p.ATK = slotATK
	}
	legitDEF := slotDEF + levelDEF + 1 + 4 + temperCap
	if p.DEF > legitDEF {
		p.DEF = legitDEF
	}
	if p.DEF < slotDEF {
		p.DEF = slotDEF
	}
	p.GearTracked = true
}

// equipWeapon replaces the weapon slot bonus instead of stacking it. It returns
// false (and leaves gear unchanged) when the find is not an upgrade.
func equipWeapon(p *Player, gear GearPiece) bool {
	cur := p.WeaponBonus
	better := gear.ATK > cur || (gear.ATK == cur && rarityRank(gear.Rarity) > rarityRank(p.EquippedWeapon.Rarity))
	if !better {
		return false
	}
	p.ATK += gear.ATK - cur
	p.WeaponBonus = gear.ATK
	p.EquippedWeapon = gear
	p.WeaponName = gear.Name
	return true
}

// equipArmor replaces the armor slot bonus instead of stacking it.
func equipArmor(p *Player, gear GearPiece) bool {
	cur := p.ArmorBonus
	better := gear.DEF > cur || (gear.DEF == cur && rarityRank(gear.Rarity) > rarityRank(p.EquippedArmor.Rarity))
	if !better {
		return false
	}
	p.DEF += gear.DEF - cur
	p.ArmorBonus = gear.DEF
	p.EquippedArmor = gear
	return true
}

// addTemper applies a small permanent ATK blessing bounded by temperCap.
func addTemper(p *Player) bool {
	if p.TemperATK >= temperCap {
		return false
	}
	p.TemperATK++
	p.ATK++
	return true
}
