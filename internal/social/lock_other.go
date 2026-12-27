//go:build !darwin && !linux

package social

import "errors"

func flockExclusiveNB(int) error {
	return errors.New("social: lock not supported")
}

func flockUnlock(int) error { return nil }
