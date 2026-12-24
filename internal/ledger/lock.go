package ledger

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

// ErrBusy is the lock-not-acquired failure. Callers map it to exit 3 or HTTP 503.
var ErrBusy = errors.New("ledger busy")

// Five sleeps after the first non-blocking try. The waits sum to 500 ms
// plus at most 25 ms of jitter. There is no queue past that.
var lockSleeps = [...]time.Duration{
	20 * time.Millisecond,
	40 * time.Millisecond,
	80 * time.Millisecond,
	160 * time.Millisecond,
	200 * time.Millisecond,
}

func lockExclusive(ctx context.Context, f *os.File) error {
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("claim: ledger lock: %w", err)
		}
		err := flockExclusiveNB(int(f.Fd()))
		if err == nil {
			return nil
		}
		if !isWouldBlock(err) {
			return fmt.Errorf("claim: ledger lock: %w", err)
		}
		if attempt >= len(lockSleeps) {
			return fmt.Errorf("claim: %w", ErrBusy)
		}
		extra, err := jitter()
		if err != nil {
			return fmt.Errorf("claim: ledger lock: %w", err)
		}
		if err := sleep(ctx, lockSleeps[attempt]+extra); err != nil {
			return fmt.Errorf("claim: ledger lock: %w", err)
		}
	}
}

func unlock(f *os.File) error {
	return flockUnlock(int(f.Fd()))
}

func isWouldBlock(err error) bool {
	return errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK)
}

func jitter() (time.Duration, error) {
	var b [1]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, err
	}
	return time.Duration(b[0]%6) * time.Millisecond, nil
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
