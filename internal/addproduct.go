package internal

import (
	"Assignment/helper"
	"encoding/json"
	"net/http"
)

func (ps *ProductStore) AddProductHandler(w http.ResponseWriter, r *http.Request) {
	product, ok := r.Context().
		Value(ProductContextKey).(*Product)

	if !ok || product == nil {
		http.Error(w, "invalid product", http.StatusBadRequest)
		return
	}

	shardIndex := helper.GetShardIndex(product.SKU,int(totalShards))
	shard := &ps.shards[shardIndex]

	shard.mu.Lock()
	defer shard.mu.Unlock()

	if _, exists := shard.products[product.SKU]; exists {
		http.Error(w, "duplicate sku", http.StatusConflict)
		return
	}

	product.ID = product.SKU

	shard.products[product.SKU] = product

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(product)
}