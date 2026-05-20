package internal

import (
	"Assignment/helper"
	"encoding/json"
	"net/http"
	"strings"
)

func (ps *ProductStore) GetProductHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	sku := strings.TrimPrefix(r.URL.Path, "/products/")

	if sku == "" {
		helper.SendJSONError(w, "missing product id", http.StatusBadRequest)
		return
	}

	shardIndex := helper.GetShardIndex(sku,int(totalShards))
	shard := &ps.shards[shardIndex]

	shard.mu.RLock()
	product, exists := shard.products[sku]
	shard.mu.RUnlock()

	if !exists {
		helper.SendJSONError(w, "product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(product)
}