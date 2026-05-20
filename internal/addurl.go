package internal

import (
	"Assignment/helper"
	"encoding/json"
	"net/http"
	"strings"
)

func (ps *ProductStore) AddMediaHandler(w http.ResponseWriter,r *http.Request,){

	productID := strings.TrimPrefix(r.URL.Path, "/products/")
	productID = strings.TrimSuffix(productID, "/media")

	if productID == "" {
		helper.SendJSONError(w, "missing product id", http.StatusBadRequest)
		return
	}

	var req MediaRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
	     helper.SendJSONError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.ImageURLs) == 0 && len(req.VideoURLs) == 0 {
		helper.SendJSONError(w, "at least one url is required", http.StatusBadRequest)
		return
	}

	
	if len(req.ImageURLs) > 20 || len(req.VideoURLs) > 20 {
		helper.SendJSONError(w, "max 20 urls allowed per array", http.StatusBadRequest)
		return
	}

	if !validateURLs(req.ImageURLs) ||
		!validateURLs(req.VideoURLs) {

		helper.SendJSONError(w, "invalid urls", http.StatusBadRequest)
		return
	}

	shardIndex := helper.GetShardIndex(productID, int(totalShards))
	shard := &ps.shards[shardIndex]

	shard.mu.Lock()
	defer shard.mu.Unlock()

	product, ok := shard.products[productID]

	if !ok {
		helper.SendJSONError(w, "product not found", http.StatusNotFound)
		return
	}

	product.ImageURLs = append(
		product.ImageURLs,
		req.ImageURLs...,
	)

	product.VideoURLs = append(
		product.VideoURLs,
		req.VideoURLs...,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}