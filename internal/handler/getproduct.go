package handler

import (
	"Assignment/helper"
	"Assignment/internal"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (ps *ProductStore) GetProductHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	sku := strings.TrimPrefix(r.URL.Path, "/api/v1/products/")
fmt.Println(sku)
	if sku == "" {
		helper.SendJSONError(w, "missing product id", http.StatusBadRequest)
		return
	}

	shardIndex := helper.GetShardIndex(sku,int(internal.TotalShards))
	shard := &ps.shards[shardIndex]

	shard.Mu.RLock()
	product, exists := shard.Products[sku]
	shard.Mu.RUnlock()

	if !exists {
		helper.SendJSONError(w, "product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(product)
}