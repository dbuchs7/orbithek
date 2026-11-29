package auth

import (
	"errors"
	"slices"
	"testing"
)

// TestSpaceOrderIsKeptPerUserAndSurvivesReload: a person's order of
// spaces is theirs alone, recorded once, given back after a reload and
// cleared by an empty one (ADR-draft-a-person-orders-their-rooms).
func TestSpaceOrderIsKeptPerUserAndSurvivesReload(t *testing.T) {
	a, j, _ := newAccounts(t)
	anna, err := a.CreateUser("anna", "anna's password")
	noErr(t, err)
	ben, err := a.CreateUser("ben", "ben's password")
	noErr(t, err)
	if got := a.SpaceOrder(anna.ID); got != nil {
		t.Fatalf("a new user has an order %v", got)
	}
	noErr(t, a.SetSpaceOrder(anna.ID, []string{"OPS", "PLAT", "HR"}))
	n := len(j.records)
	noErr(t, a.SetSpaceOrder(anna.ID, []string{"OPS", "PLAT", "HR"}))
	if len(j.records) != n {
		t.Error("an unchanged order was recorded again")
	}
	if got := a.SpaceOrder(ben.ID); got != nil {
		t.Fatalf("ben has anna's order: %v", got)
	}
	for name, bad := range map[string][]string{"lower case": {"plat"}, "twice": {"PLAT", "OPS", "PLAT"}, "empty key": {""}, "too many": make([]string, maxOrderedSpaces+1)} {
		if err := a.SetSpaceOrder(anna.ID, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := a.SetSpaceOrder("nobody", []string{"PLAT"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown user: %v", err)
	}

	b, err := New(j.records, j.append, WithIterations(1000))
	noErr(t, err)
	if got := b.SpaceOrder(anna.ID); !slices.Equal(got, []string{"OPS", "PLAT", "HR"}) {
		t.Fatalf("after reload: %v", got)
	}
	noErr(t, b.SetSpaceOrder(anna.ID, nil))
	if got := b.SpaceOrder(anna.ID); len(got) != 0 {
		t.Fatalf("cleared: %v", got)
	}
}
