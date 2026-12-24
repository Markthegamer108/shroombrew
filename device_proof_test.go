package main

import (
	"fmt"
	"testing"
)

func TestReserveDeviceProof(t *testing.T) {
	const id = 4444000001
	l := newRateLimiter()
	// One IPv6 site shares a limit however it rotates its /64s.
	for i := 0; i < deviceProofFailLimit; i++ {
		if _, ok := reserveDeviceProof(l, id, fmt.Sprintf("2001:db8:1:%x::1", i)); !ok {
			t.Fatalf("attempt %d refused", i)
		}
	}
	if _, ok := reserveDeviceProof(l, id, "2001:db8:1:ffff::1"); ok {
		t.Fatal("rotating /64s dodges the limit")
	}
	// The console's own address still works, and good proofs cost nothing.
	for i := 0; i < 2*deviceProofTotalLimit; i++ {
		release, ok := reserveDeviceProof(l, id, "192.0.2.1")
		if !ok {
			t.Fatalf("own address locked out after %d good proofs", i)
		}
		release()
	}
	// Many addresses together hit the console's total.
	passed := deviceProofFailLimit
	for i := 0; i < 2*deviceProofTotalLimit; i++ {
		if _, ok := reserveDeviceProof(l, id, fmt.Sprintf("10.0.%d.%d", i/250, i%250+1)); ok {
			passed++
		}
	}
	if passed != deviceProofTotalLimit {
		t.Fatalf("%d wrong proofs allowed, want %d", passed, deviceProofTotalLimit)
	}
	if _, ok := reserveDeviceProof(l, id+1, "10.0.0.1"); !ok {
		t.Fatal("another console is locked too")
	}
}
