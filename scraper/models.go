package scraper

// Product struct to store product information
type Product struct {
	Name       string
	Price      string
	PriceUnit  string
	PriceCents string
	Link       string
	Page       int
}

type PageResult struct {
	Products []Product
	Page     int
	Error    error
}
