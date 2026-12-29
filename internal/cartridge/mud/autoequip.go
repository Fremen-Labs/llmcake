package mud

import (
	"fmt"
	"strings"
)

// autoEquipBetterWeapon equips a weapon that entered the backpack during this
// command when its attack bonus is strictly higher than the weapon currently
// held. Weapons that were already in the pack, or that were just swapped out,
// are left alone.
func autoEquipBetterWeapon(st *State, before []RoomItem, equippedBefore string) string {
	prevCount := map[string]int{}
	for _, it := range before {
		prevCount[it.ID]++
	}
	seen := map[string]int{}
	bestIdx := -1
	for i, it := range st.Inventory {
		if it.Kind != "weapon" {
			continue
		}
		seen[it.ID]++
		if seen[it.ID] <= prevCount[it.ID] {
			continue
		}
		if it.ID == equippedBefore {
			continue
		}
		if bestIdx < 0 || it.AtkBonus > st.Inventory[bestIdx].AtkBonus {
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return ""
	}
	it := st.Inventory[bestIdx]
	if st.Equipment == nil {
		st.Equipment = map[string]RoomItem{}
	}
	prev, hadPrev := st.Equipment["weapon"]
	curAtk := 0
	if hadPrev {
		curAtk = prev.AtkBonus
	}
	if it.AtkBonus <= curAtk {
		return ""
	}
	st.Equipment["weapon"] = it
	st.Inventory = append(st.Inventory[:bestIdx], st.Inventory[bestIdx+1:]...)
	if hadPrev && prev.ID != "starter-pin" && prev.ID != "starter-apron" {
		st.Inventory = append(st.Inventory, prev)
	}
	recalcStats(st)
	prevName := "rolling pin"
	if hadPrev && strings.TrimSpace(prev.Name) != "" {
		prevName = prev.Name
		if strings.Contains(strings.ToLower(prevName), "rolling pin") {
			prevName = "rolling pin"
		}
	}
	return fmt.Sprintf("You grip the %s (+%d attack) instead of your %s.", it.Name, it.AtkBonus, prevName)
}
