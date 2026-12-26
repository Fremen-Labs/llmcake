package cartridge

import (
	"sync"
)

// Registry holds all registered cartridges and the active AvatarProvider.
type Registry struct {
	mu      sync.RWMutex
	order   []string
	byID    map[string]Cartridge
	avatars AvatarProvider
	store   *Store
}

// NewRegistry creates an empty cartridge registry backed by store.
func NewRegistry(store *Store, avatars AvatarProvider) *Registry {
	if avatars == nil {
		avatars = NewBuiltinAvatarProvider()
	}
	if store == nil {
		store = NewStore("")
	}
	return &Registry{
		byID:    make(map[string]Cartridge),
		avatars: avatars,
		store:   store,
	}
}

// Register adds or replaces a cartridge by its Meta().ID.
func (r *Registry) Register(c Cartridge) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := c.Meta().ID
	if _, exists := r.byID[id]; !exists {
		r.order = append(r.order, id)
	}
	r.byID[id] = c
}

// Get looks up a cartridge by ID.
func (r *Registry) Get(id string) (Cartridge, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.byID[id]
	return c, ok
}

// List returns metadata for all registered cartridges in registration order.
func (r *Registry) List(includeHidden bool) []CartridgeMeta {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]CartridgeMeta, 0, len(r.order))
	for _, id := range r.order {
		meta := r.byID[id].Meta()
		if meta.Hidden && !includeHidden {
			continue
		}
		out = append(out, meta)
	}
	return out
}

// Avatars returns the active AvatarProvider.
func (r *Registry) Avatars() AvatarProvider {
	return r.avatars
}

// Store returns the persistence store.
func (r *Registry) Store() *Store {
	return r.store
}
