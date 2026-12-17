package model

type ProductItem struct {
	ProductCode   string `json:"product_code"`
	ProductFamily string `json:"product_family"`
	Tier          string `json:"tier"`
	ProductName   string `json:"product_name"`
	Price         int64  `json:"price"`
	Stock         int    `json:"stock"`
}

type ProductListResponse struct {
	Products []ProductItem `json:"products"`
}
