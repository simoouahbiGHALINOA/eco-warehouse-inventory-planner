package inventory

import (
	"errors"
	"math"
)

var ErrInvalidStock = errors.New("stock values must be non-negative with a non-empty sku")
var ErrOverflow = errors.New("reorder point exceeds supported integer range")

type Stock struct {
	SKU         string
	OnHand      int64
	DailyDemand int64
	LeadDays    int64
	SafetyStock int64
}

func ReorderQuantity(stock Stock) (int64, error) {
	if stock.SKU == "" || stock.OnHand < 0 || stock.DailyDemand < 0 ||
		stock.LeadDays < 0 || stock.SafetyStock < 0 {
		return 0, ErrInvalidStock
	}
	if stock.LeadDays > 0 &&
		stock.DailyDemand > (math.MaxInt64-stock.SafetyStock)/stock.LeadDays {
		return 0, ErrOverflow
	}
	reorderPoint := stock.DailyDemand*stock.LeadDays + stock.SafetyStock
	if reorderPoint <= stock.OnHand {
		return 0, nil
	}
	return reorderPoint - stock.OnHand, nil
}
