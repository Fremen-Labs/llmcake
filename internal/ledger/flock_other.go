//go:build !darwin && !linux

package ledger

import (
	"fmt"
	"os"
)

func flockExclusiveNB(int) error {
	return fmt.Errorf("ledger lock is not supported on this platform")
}

func flockUnlock(int) error {
	return fmt.Errorf("ledger lock is not supported on this platform")
}

func holdLockBlocking(*os.File) error {
	return fmt.Errorf("ledger lock is not supported on this platform")
}
