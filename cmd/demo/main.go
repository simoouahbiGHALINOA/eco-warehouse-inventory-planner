package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-warehouse-inventory-planner/internal/inventory"
)

func main() {
	quantity, err := inventory.ReorderQuantity(inventory.Stock{
		SKU: "part-1", OnHand: 12, DailyDemand: 4, LeadDays: 5, SafetyStock: 3,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("reorder %d units of part-1\n", quantity)
}
