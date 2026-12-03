package main

import (
	"sync"
	"time"
)

// KeyState holds the pressed state of the keys selected for the overlay.
// Keys that are not selected are never tracked, so their presses are dropped
// at the input layer and never leave the process.
//
// Events can be lost (lock screen, UAC, system shortcuts), so Reconcile
// compares against the OS key state and releases a key only after it is
// reported up on two checks in a row and no input event for it arrived
// recently. Held keys keep sending auto-repeat events, which keeps them alive.
type KeyState struct {
	mu       sync.Mutex
	order    []string // selection order, used for the snapshot
	keys     map[string]*trackedKey
	onChange func(down []string)
}

type trackedKey struct {
	down    bool
	last    time.Time
	missing int
}

const (
	reconcileMisses = 2
	reconcileQuiet  = 1200 * time.Millisecond
)

func NewKeyState(onChange func([]string)) *KeyState {
	return &KeyState{keys: map[string]*trackedKey{}, onChange: onChange}
}

// SetTracked replaces the selected key set. Keys that are no longer selected
// are released.
func (k *KeyState) SetTracked(ids []string) {
	k.mu.Lock()
	changed := false
	next := make(map[string]*trackedKey, len(ids))
	order := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := next[id]; dup {
			continue
		}
		if old, ok := k.keys[id]; ok {
			next[id] = old
		} else {
			next[id] = &trackedKey{}
		}
		order = append(order, id)
	}
	for id, old := range k.keys {
		if _, keep := next[id]; !keep && old.down {
			changed = true
		}
	}
	k.keys, k.order = next, order
	snap := k.snapshotLocked()
	k.mu.Unlock()
	if changed && k.onChange != nil {
		k.onChange(snap)
	}
}

func (k *KeyState) Tracked(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	_, ok := k.keys[id]
	return ok
}

func (k *KeyState) TrackedIDs() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return append([]string(nil), k.order...)
}

func (k *KeyState) Set(id string, pressed bool, now time.Time) {
	k.mu.Lock()
	t, ok := k.keys[id]
	if !ok {
		k.mu.Unlock()
		return
	}
	t.last = now
	t.missing = 0
	changed := t.down != pressed
	t.down = pressed
	snap := k.snapshotLocked()
	k.mu.Unlock()
	if changed && k.onChange != nil {
		k.onChange(snap)
	}
}

func (k *KeyState) Reconcile(isDown func(id string) bool, now time.Time) {
	k.mu.Lock()
	changed := false
	for id, t := range k.keys {
		if !t.down || isDown(id) {
			t.missing = 0
			continue
		}
		t.missing++
		if t.missing >= reconcileMisses && now.Sub(t.last) >= reconcileQuiet {
			t.down = false
			t.missing = 0
			changed = true
		}
	}
	snap := k.snapshotLocked()
	k.mu.Unlock()
	if changed && k.onChange != nil {
		k.onChange(snap)
	}
}

func (k *KeyState) ReleaseAll() {
	k.mu.Lock()
	changed := false
	for _, t := range k.keys {
		changed = changed || t.down
		t.down = false
		t.missing = 0
	}
	snap := k.snapshotLocked()
	k.mu.Unlock()
	if changed && k.onChange != nil {
		k.onChange(snap)
	}
}

func (k *KeyState) Snapshot() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.snapshotLocked()
}

func (k *KeyState) snapshotLocked() []string {
	out := []string{}
	for _, id := range k.order {
		if k.keys[id].down {
			out = append(out, id)
		}
	}
	return out
}
