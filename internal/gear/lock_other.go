//go:build !darwin && !linux

package gear

import "errors"

func flockExclusiveNB(int) error {
	return errors.New("gear: lock not supported")
}

func flockUnlock(int) error { return nil }
