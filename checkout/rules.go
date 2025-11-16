package checkout

type PricingRule interface {
	AppliesTo(sku string) bool
	Apply(items []Item) float64
}

type MultiBuyRule struct {
	SKU       string
	Required  int
	ChargeFor int
}

func (rule MultiBuyRule) AppliesTo(sku string) bool {
	return rule.SKU == sku
}

func (rule MultiBuyRule) Apply(items []Item) float64 {
	quantity := len(items)
	if quantity == 0 {
		return 0.0
	}

	unitPrice := items[0].Price

	if quantity < rule.Required {
		return float64(quantity) * unitPrice
	}

	completeSets := quantity / rule.Required
	freeItems := completeSets * (rule.Required - rule.ChargeFor)
	chargeableItems := quantity - freeItems

	return float64(chargeableItems) * unitPrice
}

type BulkDiscountRule struct {
	SKU             string
	MinQty          int
	DiscountedPrice float64
}

func (rule BulkDiscountRule) AppliesTo(sku string) bool {
	return rule.SKU == sku
}

func (rule BulkDiscountRule) Apply(items []Item) float64 {
	quantity := len(items)
	if quantity == 0 {
		return 0.0
	}

	unitPrice := items[0].Price

	if quantity >= rule.MinQty {
		return float64(quantity) * rule.DiscountedPrice
	}

	return float64(quantity) * unitPrice
}
