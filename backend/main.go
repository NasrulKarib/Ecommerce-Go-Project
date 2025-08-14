package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Product represents a product in our ecommerce system
// All fields are capitalized to make them publicly accessible from other packages
type Product struct {
	ID          int     `json:"id"` // json tag
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgUrl"`
}

var productList []Product

// init function runs automatically when the package is initialized
// Perfect for setting up initial data, configurations, etc.
func init() {
	// Initialize our product list with 5 demo fruit products
	productList = []Product{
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
	
	fmt.Println("🍎 Initialized product list with", len(productList), "fruit products")
}

func getProducts(w http.ResponseWriter, r *http.Request) {
	handleCORS(w)

	sendData(w, productList, http.StatusOK)
}

func createProducts(w http.ResponseWriter, r *http.Request){
	handleCORS(w)
	handlePreflightReq(w,r)

	var newProduct Product
	decode:= json.NewDecoder(r.Body)
	err:= decode.Decode(&newProduct)
	if err != nil {
		http.Error(w, "Invalid product data", http.StatusBadRequest)
		return
	}
	newProduct.ID = len(productList) + 1 
	productList = append(productList, newProduct)

	sendData(w, newProduct, http.StatusCreated)
	
}

func handleCORS(w http.ResponseWriter){
	w.Header().Set("access-control-allow-origin", "*")
	w.Header().Set("access-control-allow-methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	w.Header().Set("access-control-allow-headers", "Content-Type")
	w.Header().Set("content-type", "application/json ")
}

func handlePreflightReq(w http.ResponseWriter, r *http.Request ){
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
}

func sendData(w http.ResponseWriter, data interface{}, statusCode int){
	w.WriteHeader(statusCode)
	encoder := json.NewEncoder(w)
	encoder.Encode(data)
}
func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /products", http.HandlerFunc(getProducts))
	mux.Handle("OPTION /products", http.HandlerFunc(createProducts))
	mux.Handle("POST /products", http.HandlerFunc(createProducts))

	fmt.Println("Server is running on port 8080")
	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
