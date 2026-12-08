package inventory

import (
	"errors"
	"math"
	"testing"
)

func TestReorderQuantityUsesDemandLeadTimeAndSafetyStock(t *testing.T) {
	got, err := ReorderQuantity(Stock{
		SKU: "part-1", OnHand: 12, DailyDemand: 4, LeadDays: 5, SafetyStock: 3,
	})
	if err != nil || got != 11 {
		t.Fatalf("ReorderQuantity() = %d, %v; want 11, nil", got, err)
	}
}

func TestReorderQuantityHandlesNoReorderAndOverflow(t *testing.T) {
	got, err := ReorderQuantity(Stock{SKU: "part-1", OnHand: 100, DailyDemand: 1, LeadDays: 2})
	if err != nil || got != 0 {
		t.Fatalf("ReorderQuantity() = %d, %v; want 0, nil", got, err)
	}
	_, err = ReorderQuantity(Stock{SKU: "part-1", DailyDemand: math.MaxInt64, LeadDays: 2})
	if !errors.Is(err, ErrOverflow) {
		t.Fatalf("ReorderQuantity() error = %v, want overflow", err)
	}
}
