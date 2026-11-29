package handler

import (
	"testing"
	"time"
)

func TestFreshFirebaseAuthentication(t *testing.T) {
	now := time.Now().UTC()
	if !freshFirebaseAuthentication(now, now) {
		t.Fatal("fresh authentication was rejected")
	}
	if freshFirebaseAuthentication(now.Add(-6*time.Minute), now) {
		t.Fatal("stale authentication was accepted")
	}
	if freshFirebaseAuthentication(now.Add(time.Minute), now) {
		t.Fatal("future authentication was accepted")
	}
}
