package main

import "testing"

func TestManualHotkey(t *testing.T) {
	for _, name := range []string{"hyper", "CTRL+option+shift+command", "cmd+shift+opt+control"} {
		h, ok := parseHotkey(name)
		if !ok || !h.modifierOnly || h.mods != modAll || h.matchesKey(0, modAll) {
			t.Errorf("%q must match the four modifiers alone, got %+v", name, h)
		}
	}
	for _, tc := range []struct {
		name string
		key  uint16
		mods int64
	}{
		{"f18", 0x4F, 0},
		{"cmd+shift+x", 0x07, flagCommand | flagShift},
		{"ctrl+opt+shift+cmd+a", 0, modAll},
	} {
		h, ok := parseHotkey(tc.name)
		if !ok || !h.matchesKey(tc.key, tc.mods) || h.matchesKey(tc.key, tc.mods^flagShift) {
			t.Errorf("ordinary shortcut %q misidentified: %+v", tc.name, h)
		}
	}
	for _, name := range []string{"", "ctrl+shift", "ctrl+unknown"} {
		if _, ok := parseHotkey(name); ok {
			t.Errorf("incomplete or unknown shortcut %q", name)
		}
	}
}

func TestHyperRelease(t *testing.T) {
	// A virtual keyboard can deliver a combined modifier report, separate
	// flag changes in either order, or duplicate changes with device-side bits.
	for _, flags := range [][]int64{
		{modAll, 0},
		{flagControl, flagControl | flagAlt, modAll &^ flagCommand, modAll,
			modAll &^ flagShift, flagCommand | flagAlt, flagAlt, 0},
		{flagCommand | 0x08, modAll | 0x0F, modAll | 0x0F, 0},
		{modAll | 1<<16, 1 << 16}, // Caps Lock state can already be on.
	} {
		var gesture hyperTap
		for i, f := range flags {
			if fired := gesture.flags(f, false); fired != (i == len(flags)-1) {
				t.Fatalf("flags %x, step %d: fired=%v", flags, i, fired)
			}
		}
		if gesture.flags(0, false) {
			t.Fatal("duplicate release converted twice")
		}
	}
}

func TestHyperWithOtherInput(t *testing.T) {
	useKey := func(g *hyperTap) {
		g.key(0x0C, true)
		g.key(0x0C, false)
	}
	for _, tc := range []struct {
		name    string
		perform func(*hyperTap)
	}{
		{"three modifiers", func(g *hyperTap) { g.flags(modAll&^flagShift, false) }},
		{"fifth key", func(g *hyperTap) {
			g.flags(modAll, false)
			useKey(g)
		}},
		{"key during release", func(g *hyperTap) {
			g.flags(modAll, false)
			g.flags(flagCommand, false)
			useKey(g)
		}},
		{"key before fourth modifier", func(g *hyperTap) {
			g.flags(flagControl, false)
			useKey(g)
			g.flags(modAll, false)
		}},
		{"key already down", func(g *hyperTap) {
			g.key(0x0C, true)
			g.flags(modAll, false)
			g.key(0x0C, false)
		}},
		{"click or scroll", func(g *hyperTap) {
			g.flags(modAll, false)
			g.interrupt()
		}},
		{"extra modifier", func(g *hyperTap) { g.flags(modAll, true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var g hyperTap
			tc.perform(&g)
			if g.flags(0, false) {
				t.Fatal("converted after other input")
			}
			if g.flags(modAll, false) || !g.flags(0, false) {
				t.Fatal("next standalone chord did not fire exactly once")
			}
		})
	}
}
