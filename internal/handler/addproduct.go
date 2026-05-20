package handler

import (
	"Assignment/helper"
	"Assignment/internal"
	"encoding/json"
	"net/http"
)

func (ps *ProductStore) AddProductHandler(w http.ResponseWriter, r *http.Request) {
	product, ok := r.Context().
		Value(ProductContextKey).(*internal.Product)

	if !ok || product == nil {
		http.Error(w, "invalid product", http.StatusBadRequest)
		return
	}

	shardIndex := helper.GetShardIndex(product.SKU,int(internal.TotalShards))
	shard := &ps.shards[shardIndex]

	shard.Mu.Lock()
	defer shard.Mu.Unlock()

	if _, exists := shard.Products[product.SKU]; exists {
		http.Error(w, "duplicate sku", http.StatusConflict)
		return
	}

	product.ID = product.SKU

	shard.Products[product.SKU] = product

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(product)
}