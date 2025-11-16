package main

import (
	"fmt"
	"zeller-golang-code/checkout"
)

func main() {
	pricingRules := []checkout.PricingRule{
		checkout.MultiBuyRule{
			SKU:       "atv",
			Required:  3,
			ChargeFor: 2,
		},
		checkout.BulkDiscountRule{
			SKU:             "ipd",
			MinQty:          4,
			DiscountedPrice: 499.99,
		},
	}

	checkoutSystem := checkout.NewCheckout(pricingRules)

	checkoutSystem.Scan(checkout.Catalogue["atv"])
	checkoutSystem.Scan(checkout.Catalogue["ipd"])
	checkoutSystem.Scan(checkout.Catalogue["ipd"])

	checkoutSystem.Scan(checkout.Catalogue["atv"])
	checkoutSystem.Scan(checkout.Catalogue["ipd"])
	checkoutSystem.Scan(checkout.Catalogue["ipd"])
	checkoutSystem.Scan(checkout.Catalogue["ipd"])

	total := checkoutSystem.Total()
	fmt.Printf("Total: $%.2f\n", total)
}
