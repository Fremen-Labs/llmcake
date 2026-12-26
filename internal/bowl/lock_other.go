//go:build !darwin && !linux

package bowl

import "errors"

func flockExclusiveNB(int) error {
	return errors.New("bowl: lock not supported")
}

func flockUnlock(int) error { return nil }
