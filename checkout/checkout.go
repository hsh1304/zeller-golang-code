package checkout

type Checkout struct {
	rules []PricingRule
	items []Item
}

func NewCheckout(rules []PricingRule) *Checkout {
	return &Checkout{
		rules: rules,
		items: make([]Item, 0),
	}
}

func (checkout *Checkout) Scan(item Item) {
	checkout.items = append(checkout.items, item)
}

func (checkout *Checkout) Total() float64 {
	itemsBySKU := checkout.groupItemsBySKU()
	total := 0.0

	for sku, items := range itemsBySKU {
		price := checkout.calculatePriceForSKU(sku, items)
		total += price
	}

	return total
}

func (checkout *Checkout) groupItemsBySKU() map[string][]Item {
	itemsBySKU := make(map[string][]Item)
	for _, item := range checkout.items {
		itemsBySKU[item.SKU] = append(itemsBySKU[item.SKU], item)
	}
	return itemsBySKU
}

func (checkout *Checkout) calculatePriceForSKU(sku string, items []Item) float64 {
	for _, rule := range checkout.rules {
		if rule.AppliesTo(sku) {
			return rule.Apply(items)
		}
	}
	
	regularPrice := 0.0
	for _, item := range items {
		regularPrice += item.Price
	}
	return regularPrice
}
