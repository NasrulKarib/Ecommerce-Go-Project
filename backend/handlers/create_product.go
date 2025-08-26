package handlers

import (
	"encoding/json"
	"net/http"
	"ecommerce/database"
	"ecommerce/utils"
)

func CreateProducts(w http.ResponseWriter, r *http.Request) {
	var newProduct database.Product
	decode := json.NewDecoder(r.Body)
	err := decode.Decode(&newProduct)

	if err != nil {
		http.Error(w, "Invalid product data", http.StatusBadRequest)
		return
	}

	newProduct.ID = len(database.ProductList) + 1
	database.ProductList = append(database.ProductList, newProduct)

	utils.SendData(w, newProduct, http.StatusCreated)

}
