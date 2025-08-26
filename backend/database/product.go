package database

import "fmt"

type Product struct {
	ID          int     `json:"id"` // json tag
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgUrl"`
}

func init() {
	// Initialize our product list with 5 demo fruit products
	ProductList = []Product{
		{
			ID:          1,
			Title:       "Fresh Red Apples",
			Description: "Crisp and sweet red apples, perfect for snacking or baking",
			Price:       2.99,
			ImgUrl:      "https://images.unsplash.com/photo-1560806887-1e4cd0b6cbd6?w=400",
		},
		{
			ID:          2,
			Title:       "Ripe Bananas",
			Description: "Yellow ripe bananas, rich in potassium and natural sweetness",
			Price:       1.49,
			ImgUrl:      "https://images.unsplash.com/photo-1571771894821-ce9b6c11b08e?w=400",
		},
		{
			ID:          3,
			Title:       "Juicy Oranges",
			Description: "Fresh Valencia oranges, packed with Vitamin C and flavor",
			Price:       3.49,
			ImgUrl:      "https://images.unsplash.com/photo-1547514701-42782101795e?w=400",
		},
		{
			ID:          4,
			Title:       "Sweet Strawberries",
			Description: "Fresh picked strawberries, perfect for desserts and smoothies",
			Price:       4.99,
			ImgUrl:      "https://images.unsplash.com/photo-1464965911861-746a04b4bca6?w=400",
		},
		{
			ID:          5,
			Title:       "Tropical Pineapple",
			Description: "Sweet and tangy pineapple, rich in enzymes and tropical flavor",
			Price:       5.99,
			ImgUrl:      "https://images.unsplash.com/photo-1550258987-190a2d41a8ba?w=400",
		},
	}

	fmt.Println("🍎 Initialized product list with", len(ProductList), "fruit products")
}
