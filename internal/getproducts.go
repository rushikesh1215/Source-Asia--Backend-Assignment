package internal

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (ps *ProductStore) ListProductsHandler(w http.ResponseWriter,r *http.Request,) {
	query := r.URL.Query()

	limit := 10
	offset := 0

	if l := query.Get("limit"); l != "" {
		parsed, err := strconv.Atoi(l)

		if err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if limit > 100 {
		limit = 100
	}

	if o := query.Get("offset"); o != "" {
		parsed, err := strconv.Atoi(o)

		if err == nil && parsed >= 0 {
			offset = parsed
		}
	}


	products := make([]ProductListItem, 0)

	skipped := 0

	for i := range ps.shards {

		shard := &ps.shards[i]

		shard.mu.RLock()

		for _, product := range shard.products {

			if skipped < offset {
				skipped++
				continue
			}

			if len(products) >= limit {
				break
			}

			products = append(products, ProductListItem{
				ID:         product.ID,
				Name:       product.Name,
				SKU:        product.SKU,
				ImageCount: len(product.ImageURLs),
				VideoCount: len(product.VideoURLs),
			})
		}

		shard.mu.RUnlock()

		if len(products) >= limit {
			break
		}
	}

	response := map[string]any{
		"limit":    limit,
		"offset":   offset,
		"count":    len(products),
		"products": products,
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(response)
}