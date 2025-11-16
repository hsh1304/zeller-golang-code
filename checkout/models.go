package checkout

type Item struct {
	SKU   string
	Name  string
	Price float64
}

var Catalogue = map[string]Item{
	"ipd": {SKU: "ipd", Name: "Super iPad", Price: 549.99},
	"mbp": {SKU: "mbp", Name: "MacBook Pro", Price: 1399.99},
	"atv": {SKU: "atv", Name: "Apple TV", Price: 109.50},
	"vga": {SKU: "vga", Name: "VGA adapter", Price: 30.00},
}
