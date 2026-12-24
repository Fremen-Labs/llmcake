// Package pick chooses a cake index and a size from a claim id.
package pick

import (
	"encoding/binary"
	"fmt"
	"math"
)

var sizes = [4]string{"sliver", "slice", "wedge", "slab"}

// Size is the top two bits of byte 8, mapped onto four names.
func Size(id [32]byte) string {
	return sizes[id[8]>>6]
}

// Label is the human size sentence without a period.
func Label(size string) string {
	switch size {
	case "sliver":
		return "A sliver"
	case "slice":
		return "A slice"
	case "wedge":
		return "A wedge"
	case "slab":
		return "A slab"
	default:
		return ""
	}
}

// CakeIndex is the first eight bytes, big-endian, modulo n.
func CakeIndex(id [32]byte, n int) (int, error) {
	if n <= 0 {
		return 0, fmt.Errorf("pick: empty catalog")
	}
	mod := binary.BigEndian.Uint64(id[:8]) % uint64(n)
	if mod > uint64(math.MaxInt) {
		return 0, fmt.Errorf("pick: index overflow")
	}
	return int(mod), nil
}
