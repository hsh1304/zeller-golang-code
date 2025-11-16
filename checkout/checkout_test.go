package checkout

import (
	"math"
	"testing"
)

func Test3For2Deal(t *testing.T) {
	pricingRules := []PricingRule{
		MultiBuyRule{SKU: "atv", Required: 3, ChargeFor: 2},
	}

	checkoutSystem := NewCheckout(pricingRules)

	checkoutSystem.Scan(Catalogue["atv"])
	checkoutSystem.Scan(Catalogue["atv"])
	checkoutSystem.Scan(Catalogue["atv"])
	checkoutSystem.Scan(Catalogue["vga"])

	expectedTotal := 249.00
	actualTotal := checkoutSystem.Total()

	if math.Abs(actualTotal-expectedTotal) > 0.01 {
		t.Errorf("Expected total $%.2f, but got $%.2f", expectedTotal, actualTotal)
	}
}

func TestBulkDiscount(t *testing.T) {
	pricingRules := []PricingRule{
		MultiBuyRule{SKU: "atv", Required: 3, ChargeFor: 2},
		BulkDiscountRule{SKU: "ipd", MinQty: 4, DiscountedPrice: 499.99},
	}

	checkoutSystem := NewCheckout(pricingRules)

	checkoutSystem.Scan(Catalogue["atv"])
	checkoutSystem.Scan(Catalogue["ipd"])
	checkoutSystem.Scan(Catalogue["ipd"])
	checkoutSystem.Scan(Catalogue["atv"])
	checkoutSystem.Scan(Catalogue["ipd"])
	checkoutSystem.Scan(Catalogue["ipd"])
	checkoutSystem.Scan(Catalogue["ipd"])

	expectedTotal := 2718.95
	actualTotal := checkoutSystem.Total()

	if math.Abs(actualTotal-expectedTotal) > 0.01 {
		t.Errorf("Expected total $%.2f, but got $%.2f", expectedTotal, actualTotal)
	}
}
