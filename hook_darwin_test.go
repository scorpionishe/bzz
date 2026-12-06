//go:build darwin

package main

import "testing"

func TestSentinelKeycodeIgnoredOnMac(t *testing.T) {
	if !isTrackableMacKey(0x00) || !isTrackableMacKey(0x30) || !isTrackableMacKey(0x7E) {
		t.Fatal("real macOS keycodes 0x00..0x7E must remain trackable")
	}
	if isTrackableMacKey(0x7F) || isTrackableMacKey(0xFF) {
		t.Fatal("synthetic/sentinel keycodes >= 0x7F must be ignored")
	}
}
