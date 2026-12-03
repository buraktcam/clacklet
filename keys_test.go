package main

import (
	"reflect"
	"testing"
	"time"
)

func TestCatalogIsConsistent(t *testing.T) {
	if len(catalog) < 80 {
		t.Fatalf("catalog too small: %d", len(catalog))
	}
	for scan, id := range map[uint16]string{0x11: "KeyW", 0x1E: "KeyA", 0x1F: "KeyS", 0x20: "KeyD", 0x39: "Space", 0x2A: "ShiftLeft"} {
		if k := catalogLookup(scan, false); k == nil || k.ID != id {
			t.Fatalf("scan %#x -> %v, want %s", scan, k, id)
		}
	}
	// Extended keys are told apart from their non-extended twins.
	if k := catalogLookup(0x1D, true); k == nil || k.ID != "ControlRight" {
		t.Fatalf("E0 1D -> %v", k)
	}
	if k := catalogLookup(0x48, true); k == nil || k.ID != "ArrowUp" {
		t.Fatalf("E0 48 -> %v", k)
	}
	// The fake shift Windows sends around arrow keys (E0 2A) is not a key.
	if catalogLookup(0x2A, true) != nil {
		t.Fatal("E0 2A must be ignored")
	}
	for _, k := range catalog {
		if k.W <= 0 || k.H <= 0 || k.Label == "" {
			t.Fatalf("bad key %+v", k)
		}
	}
}

func TestOnlyTrackedKeysReport(t *testing.T) {
	var events [][]string
	k := NewKeyState(func(d []string) { events = append(events, d) })
	k.SetTracked([]string{"KeyW", "KeyA", "KeyS", "KeyD"})
	now := time.Now()
	k.Set("KeyQ", true, now) // not selected: dropped
	k.Set("KeyW", true, now)
	k.Set("KeyW", true, now) // auto-repeat: no new event
	k.Set("KeyD", true, now)
	k.Set("KeyW", false, now)
	want := [][]string{{"KeyW"}, {"KeyW", "KeyD"}, {"KeyD"}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestDeselectReleasesKey(t *testing.T) {
	var last []string
	k := NewKeyState(func(d []string) { last = d })
	k.SetTracked([]string{"KeyW", "Space"})
	k.Set("Space", true, time.Now())
	k.SetTracked([]string{"KeyW"})
	if len(last) != 0 || len(k.Snapshot()) != 0 {
		t.Fatalf("deselected key still down: %v", last)
	}
}

func TestReconcileReleasesLostKeyUp(t *testing.T) {
	k := NewKeyState(nil)
	k.SetTracked([]string{"KeyA"})
	start := time.Now()
	k.Set("KeyA", true, start)
	up := func(string) bool { return false }

	k.Reconcile(up, start.Add(250*time.Millisecond))
	k.Reconcile(up, start.Add(500*time.Millisecond))
	if got := k.Snapshot(); len(got) != 1 {
		t.Fatalf("released too early: %v", got)
	}
	k.Reconcile(up, start.Add(1500*time.Millisecond))
	if got := k.Snapshot(); len(got) != 0 {
		t.Fatalf("lost key-up not corrected: %v", got)
	}
}

func TestReconcileKeepsHeldKey(t *testing.T) {
	k := NewKeyState(nil)
	k.SetTracked([]string{"KeyS"})
	start := time.Now()
	k.Set("KeyS", true, start)
	down := func(string) bool { return true }
	for i := 1; i < 20; i++ {
		k.Reconcile(down, start.Add(time.Duration(i)*time.Second))
	}
	if got := k.Snapshot(); !reflect.DeepEqual(got, []string{"KeyS"}) {
		t.Fatalf("held key released: %v", got)
	}
}

func TestConfigNormalize(t *testing.T) {
	x, y := 3.13, -2.0
	c := Config{Port: 1, Style: "x", Accent: "red", Size: 999, Gap: -3, Radius: 99, Opacity: 300,
		Layout: "weird", GlowStrength: 500, Idle: IdleConfig{Mode: "nope", Delay: 0, Opacity: -5},
		Keys: []KeyConfig{{ID: "KeyW", Color: "#ff0000"}, {ID: "KeyW"}, {ID: "Bogus"}, {ID: "Space", Color: "blue", X: &x, Y: &y}}}
	c.Normalize()
	d := DefaultConfig()
	if c.Port != d.Port || c.Style != d.Style || c.Accent != d.Accent || c.Size != 200 || c.Gap != 0 ||
		c.Radius != 40 || c.Opacity != 100 || c.Layout != "keyboard" || c.GlowStrength != 100 ||
		c.Idle.Mode != "always" || c.Idle.Delay != 1 || c.Idle.Opacity != 0 {
		t.Fatalf("normalize: %+v", c)
	}
	if len(c.Keys) != 2 || c.Keys[0].Color != "#ff0000" || c.Keys[1].Color != "" {
		t.Fatalf("keys: %+v", c.Keys)
	}
	if *c.Keys[1].X != 3.25 || *c.Keys[1].Y != 0 {
		t.Fatalf("grid snap: %v %v", *c.Keys[1].X, *c.Keys[1].Y)
	}
}

func TestMigrateV1Config(t *testing.T) {
	v1 := []byte(`{"port":7900,"style":"light","accent":"#5DCAA5","size":80,"gap":6,"radius":10,"opacity":40,"pressEffect":false}`)
	c, err := parseConfig(v1)
	if err != nil {
		t.Fatal(err)
	}
	if c.Version != 2 || c.Port != 7900 || c.Style != "light" || c.Accent != "#5DCAA5" || c.Size != 80 || c.PressEffect {
		t.Fatalf("v1 values lost: %+v", c)
	}
	if !reflect.DeepEqual(c.KeyIDs(), []string{"KeyW", "KeyA", "KeyS", "KeyD"}) || c.Layout != "keyboard" {
		t.Fatalf("v1 keys: %+v", c.Keys)
	}
	if c.Glow || c.Wave || c.Idle.Mode != "always" {
		t.Fatalf("v1 should keep its look: %+v", c)
	}
}

func TestEmptySelectionIsAllowed(t *testing.T) {
	c, err := parseConfig([]byte(`{"version":2,"keys":[]}`))
	if err != nil || len(c.Keys) != 0 {
		t.Fatalf("got %+v, %v", c.Keys, err)
	}
}
