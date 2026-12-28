package gear

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sync"
	"syscall"
	"time"

	"llmcake/data"
	"llmcake/internal/jsonx"
)

// ErrUnknown is an id not in the catalog.
var ErrUnknown = errors.New("gear: unknown")

// ErrInsufficient means the install does not have enough awarded slices.
var ErrInsufficient = errors.New("gear: insufficient")

// ErrRankLocked means the install's Baker Rank is below the item's min_rank.
var ErrRankLocked = errors.New("gear: rank locked")

// ErrInvalid is a request that cannot be applied.
var ErrInvalid = errors.New("gear: invalid")

// ErrUnknownCharacter is a character id that is not in the vendored manifest.
var ErrUnknownCharacter = errors.New("gear: unknown character")

// ErrBusy is a lock that was not acquired.
var ErrBusy = errors.New("gear busy")

// RankLockedError carries the required and current Baker Ranks when an item is locked.
type RankLockedError struct {
	RequiredRank int
	CurrentRank  int
}

func (e *RankLockedError) Error() string {
	return fmt.Sprintf("requires Baker Rank %d (%s)", e.RequiredRank, RankTitle(e.RequiredRank))
}

func (e *RankLockedError) Unwrap() error { return ErrRankLocked }

// applyMu serializes concurrent in-process gear mutations so balance checks
// and writes cannot race across goroutines before hitting flock.
var applyMu sync.Mutex

type fileDoc struct {
	V           int              `json:"v"`
	Buys        []buy            `json:"buys"`
	WishlistID  string           `json:"wishlist_id,omitempty"`
	Treats      map[string]int64 `json:"treats,omitempty"`
	TreatSpends int              `json:"treat_spends,omitempty"`
	Avatar      *Avatar          `json:"avatar,omitempty"`
}

type buy struct {
	ID       string `json:"id"`
	Price    int    `json:"price"`
	Equipped bool   `json:"equipped"`
}

// State is the collapsed shop for one install.
type State struct {
	Owned      map[string]bool
	Equipped   map[string]bool
	Spent      int
	WishlistID string
	Treats     map[string]int64
	Avatar     *Avatar
}

// Load reads gear.json. A missing file is an empty shop.
func Load(home string) (State, error) {
	st := emptyState()
	if home == "" {
		return st, nil
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return st, nil
		}
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	defer root.Close()
	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	st = collapse(doc)
	if roomFurniturePending(st) {
		return ensureRoomFurniture(home)
	}
	st.Avatar = avatarFromDoc(doc, home, st)
	return st, nil
}

// Apply purchases or toggles equip. slices is the lifetime award count.
func Apply(ctx context.Context, home, id string, equip bool, slices int) (State, error) {
	return ApplyWithCounter(ctx, home, id, equip, func() (int, error) {
		return slices, nil
	})
}

// ApplyWithCounter purchases or toggles equip while computing the awarded slice
// count inside the exclusive lock so concurrent purchases cannot overspend.
func ApplyWithCounter(ctx context.Context, home, id string, equip bool, countSlices func() (int, error)) (State, error) {
	return ApplyWithWalletCounter(ctx, home, id, equip, countSlices, nil)
}

// ApplyWithWalletCounter is ApplyWithCounter with otherSpent reporting slices
// already spent outside the gear ledger (for example cartridge expansions).
// Affordability uses lifetime slices minus gear spend minus otherSpent, while
// baker rank still uses lifetime slices.
func ApplyWithWalletCounter(ctx context.Context, home, id string, equip bool, countSlices func() (int, error), otherSpent func() (int, error)) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, fmt.Errorf("gear: %w", err)
	}
	item, err := Lookup(id)
	if err != nil {
		return State{}, fmt.Errorf("%w", ErrUnknown)
	}
	if home == "" {
		return State{}, fmt.Errorf("gear: empty home")
	}
	if countSlices == nil {
		return State{}, fmt.Errorf("gear: nil slice counter")
	}

	return withLockedDoc(ctx, home, func(doc *fileDoc) error {
		st := collapse(*doc)
		owned := st.Owned[id]
		if !owned {
			if !equip {
				return fmt.Errorf("%w", ErrInvalid)
			}
			slices, err := countSlices()
			if err != nil {
				return err
			}
			rank, _, _ := BakerRankFor(slices)
			if rank < item.MinRank {
				return &RankLockedError{RequiredRank: item.MinRank, CurrentRank: rank}
			}
			other, err := readOtherSpent(otherSpent)
			if err != nil {
				return err
			}
			if slices-st.Spent-other < item.Price {
				return fmt.Errorf("%w", ErrInsufficient)
			}
			doc.Buys = append(doc.Buys, buy{ID: id, Price: item.Price, Equipped: true})
			if doc.WishlistID == id {
				doc.WishlistID = ""
			}
		} else {
			doc.Buys = append(doc.Buys, buy{ID: id, Price: 0, Equipped: equip})
		}
		unlockOwnedRoomFurniture(doc)
		syncAvatarEquip(doc)
		return nil
	})
}

func unlockExclusiveFurniture(doc *fileDoc, room string) {
	st := collapse(*doc)
	for _, id := range data.ExclusiveFurniture(room) {
		if st.Owned[id] {
			continue
		}
		if _, err := Lookup(id); err != nil {
			continue
		}
		doc.Buys = append(doc.Buys, buy{ID: id, Price: 0, Equipped: true})
		st.Owned[id] = true
	}
}

func unlockOwnedRoomFurniture(doc *fileDoc) {
	st := collapse(*doc)
	for _, room := range data.RoomIDs() {
		if st.Owned[room] {
			unlockExclusiveFurniture(doc, room)
		}
	}
}

func roomFurniturePending(st State) bool {
	for _, room := range data.RoomIDs() {
		if !st.Owned[room] {
			continue
		}
		for _, id := range data.ExclusiveFurniture(room) {
			if st.Owned[id] {
				continue
			}
			if _, err := Lookup(id); err == nil {
				return true
			}
		}
	}
	return false
}

func ensureRoomFurniture(home string) (State, error) {
	return withLockedDoc(context.Background(), home, func(doc *fileDoc) error {
		unlockOwnedRoomFurniture(doc)
		return nil
	})
}

// readOtherSpent returns spend recorded outside the gear ledger, or 0 when nil.
func readOtherSpent(otherSpent func() (int, error)) (int, error) {
	if otherSpent == nil {
		return 0, nil
	}
	other, err := otherSpent()
	if err != nil {
		return 0, err
	}
	if other < 0 {
		other = 0
	}
	return other, nil
}

func syncAvatarEquip(doc *fileDoc) {
	if doc.Avatar == nil {
		return
	}
	st := collapse(*doc)
	doc.Avatar.EquippedItems = equippedFromGear(st)
	doc.Avatar.Stage = equippedRoom(st)
}

func equippedRoom(st State) string {
	for _, id := range data.RoomIDs() {
		if st.Equipped[id] {
			return id
		}
	}
	return "none"
}

// SetWishlist pins an item id to the wishlist, or clears the pin when itemID is empty.
func SetWishlist(ctx context.Context, home, itemID string) (State, error) {
	if err := ctx.Err(); err != nil {
		return State{}, fmt.Errorf("gear: %w", err)
	}
	if itemID != "" {
		if _, err := Lookup(itemID); err != nil {
			return State{}, fmt.Errorf("%w", ErrUnknown)
		}
	}
	if home == "" {
		return State{}, fmt.Errorf("gear: empty home")
	}
	return withLockedDoc(ctx, home, func(doc *fileDoc) error {
		doc.WishlistID = itemID
		return nil
	})
}

// ApplyTreat activates or extends a timed bakery treat using a fixed slice count.
func ApplyTreat(ctx context.Context, home, treatID string, now time.Time, slices int) (State, Treat, error) {
	return ApplyTreatWithCounter(ctx, home, treatID, now, func() (int, error) {
		return slices, nil
	})
}

// ApplyTreatWithCounter atomically spends slices for a bakery treat inside the exclusive lock.
func ApplyTreatWithCounter(ctx context.Context, home, treatID string, now time.Time, countSlices func() (int, error)) (State, Treat, error) {
	return ApplyTreatWithWalletCounter(ctx, home, treatID, now, countSlices, nil)
}

// ApplyTreatWithWalletCounter is ApplyTreatWithCounter with otherSpent reporting
// slices already spent outside the gear ledger (for example cartridge expansions).
func ApplyTreatWithWalletCounter(ctx context.Context, home, treatID string, now time.Time, countSlices func() (int, error), otherSpent func() (int, error)) (State, Treat, error) {
	if err := ctx.Err(); err != nil {
		return State{}, Treat{}, fmt.Errorf("gear: %w", err)
	}
	tr, err := LookupTreat(treatID)
	if err != nil {
		return State{}, Treat{}, fmt.Errorf("%w", ErrUnknown)
	}
	if home == "" {
		return State{}, Treat{}, fmt.Errorf("gear: empty home")
	}
	if countSlices == nil {
		return State{}, Treat{}, fmt.Errorf("gear: nil slice counter")
	}
	if now.IsZero() {
		now = time.Now()
	}
	nowMs := now.UnixMilli()
	durMs := int64(tr.DurationHours) * int64(time.Hour/time.Millisecond)

	st, err := withLockedDoc(ctx, home, func(doc *fileDoc) error {
		st := collapse(*doc)
		slices, err := countSlices()
		if err != nil {
			return err
		}
		other, err := readOtherSpent(otherSpent)
		if err != nil {
			return err
		}
		if slices-st.Spent-other < tr.Price {
			return fmt.Errorf("%w", ErrInsufficient)
		}
		if doc.Treats == nil {
			doc.Treats = map[string]int64{}
		}
		base := nowMs
		if cur := doc.Treats[treatID]; cur > base {
			base = cur
		}
		doc.Treats[treatID] = base + durMs
		doc.TreatSpends += tr.Price
		return nil
	})
	if err != nil {
		return State{}, Treat{}, err
	}
	for _, one := range DecorateTreats(st, now) {
		if one.ID == treatID {
			return st, one, nil
		}
	}
	return st, tr, nil
}

func withLockedDoc(ctx context.Context, home string, mutate func(doc *fileDoc) error) (State, error) {
	applyMu.Lock()
	defer applyMu.Unlock()

	if err := os.MkdirAll(home, 0o700); err != nil {
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return State{}, fmt.Errorf("gear: home: %w", err)
	}
	defer root.Close()
	lf, err := root.OpenFile("gear.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("gear: lock: %w", err)
	}
	defer lf.Close()
	if err := lf.Chmod(0o600); err != nil {
		return State{}, fmt.Errorf("gear: lock chmod: %w", err)
	}
	if err := lockExclusive(ctx, lf); err != nil {
		return State{}, err
	}
	defer func() { _ = flockUnlock(int(lf.Fd())) }()

	doc, err := readDoc(root)
	if err != nil {
		return State{}, err
	}
	if err := mutate(&doc); err != nil {
		return State{}, err
	}
	doc.V = 1
	body, err := jsonx.Encode(doc)
	if err != nil {
		return State{}, err
	}
	tmp, err := root.OpenFile("gear.json.tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return State{}, fmt.Errorf("gear: write: %w", err)
	}
	_, werr := tmp.Write(body)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = root.Remove("gear.json.tmp")
		return State{}, fmt.Errorf("gear: write: %w", errors.Join(werr, cerr))
	}
	if err := root.Rename("gear.json.tmp", "gear.json"); err != nil {
		return State{}, fmt.Errorf("gear: write: %w", err)
	}
	st := collapse(doc)
	st.Avatar = avatarFromDoc(doc, home, st)
	return st, nil
}

func emptyState() State {
	return State{Owned: map[string]bool{}, Equipped: map[string]bool{}, Treats: map[string]int64{}}
}

func readDoc(root *os.Root) (fileDoc, error) {
	f, err := root.Open("gear.json")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fileDoc{V: 1}, nil
		}
		return fileDoc{}, fmt.Errorf("gear: read: %w", err)
	}
	defer f.Close()
	body, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return fileDoc{}, fmt.Errorf("gear: read: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return fileDoc{V: 1}, nil
	}
	// Tolerate unknown fields from older gear.json schemas without failing load.
	var doc fileDoc
	if err := json.Unmarshal(body, &doc); err != nil {
		return fileDoc{}, fmt.Errorf("gear: decode: %w", err)
	}
	return doc, nil
}

func wearSlot(it Item) string {
	switch it.Category {
	case "desk_objects":
		return "held_prop"
	case "hobbies":
		return "held_prop_left"
	default:
		return it.Category
	}
}

func collapse(doc fileDoc) State {
	st := emptyState()
	first := map[string]int{}
	equippedBySlot := map[string]string{}
	for _, b := range doc.Buys {
		it, err := Lookup(b.ID)
		if err != nil {
			continue
		}
		if _, ok := first[b.ID]; !ok {
			first[b.ID] = b.Price
			st.Spent += b.Price
		}
		st.Owned[b.ID] = true
		slot := wearSlot(it)
		if b.Equipped {
			if it.Category != "furniture" {
				if prev, ok := equippedBySlot[slot]; ok && prev != b.ID {
					st.Equipped[prev] = false
				}
				equippedBySlot[slot] = b.ID
			}
			st.Equipped[b.ID] = true
		} else {
			if equippedBySlot[slot] == b.ID {
				delete(equippedBySlot, slot)
			}
			st.Equipped[b.ID] = false
		}
	}
	if doc.WishlistID != "" {
		if _, err := Lookup(doc.WishlistID); err == nil {
			st.WishlistID = doc.WishlistID
		}
	}
	if doc.TreatSpends > 0 {
		st.Spent += doc.TreatSpends
	}
	for id, exp := range doc.Treats {
		if _, err := LookupTreat(id); err == nil && exp > 0 {
			st.Treats[id] = exp
		}
	}
	if doc.Avatar != nil {
		cp := *doc.Avatar
		st.Avatar = &cp
	}
	return st
}

func lockExclusive(ctx context.Context, f *os.File) error {
	sleeps := [...]time.Duration{20 * time.Millisecond, 40 * time.Millisecond, 80 * time.Millisecond, 160 * time.Millisecond, 200 * time.Millisecond}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("gear: lock: %w", err)
		}
		err := flockExclusiveNB(int(f.Fd()))
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EWOULDBLOCK) {
			return fmt.Errorf("gear: lock: %w", err)
		}
		if attempt >= len(sleeps) {
			return fmt.Errorf("%w", ErrBusy)
		}
		timer := time.NewTimer(sleeps[attempt])
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("gear: lock: %w", ctx.Err())
		case <-timer.C:
		}
	}
}
