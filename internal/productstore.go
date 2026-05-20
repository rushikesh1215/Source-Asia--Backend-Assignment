package internal

import (
	"Assignment/helper"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type contextKey string

const ProductContextKey contextKey = "product"

type ProductStore struct {
	shards []ProductShard
}

func NewProductStore() *ProductStore {

	shards := make([]ProductShard, totalShards)

	for i := range shards {
		shards[i] = ProductShard{
			products: make(map[string]*Product),
		}
	}

	return &ProductStore{
		shards: shards,
	}
}

func validateURLs(urls []string) bool {

		for _, rawURL := range urls {
		
			if len(rawURL) > 2048 {
					return false
				}

			parsedURL, err := url.Parse(rawURL)

			if err != nil {
					return false				
				}

			if parsedURL.Scheme != "http" &&
					parsedURL.Scheme != "https" {
					return false
				}
			}
			return true
}



func (ps ProductStore) ValidationMiddleware(next http.HandlerFunc,) http.HandlerFunc {

	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request,) {

		var product Product

		err := json.NewDecoder(r.Body).Decode(&product)

		if err != nil {
			helper.SendJSONError(
				w,
				"invalid request body",
				http.StatusBadRequest,
			)
			return
		}

		
		if strings.TrimSpace(product.Name) == "" {
			helper.SendJSONError(
				w,
				"name is required",
				http.StatusBadRequest,
			)
			return
		}

		if strings.TrimSpace(product.SKU) == "" {
			helper.SendJSONError(
				w,
				"sku is required",
				http.StatusBadRequest,
			)
			return
		}

		
		if len(product.ImageURLs) > 20 {
			helper.SendJSONError(
				w,
				"maximum 20 image urls allowed",
				http.StatusBadRequest,
			)
			return
		}

		if len(product.VideoURLs) > 20 {
			helper.SendJSONError(
				w,
				"maximum 20 video urls allowed",
				http.StatusBadRequest,
			)
			return
		}


		if !validateURLs(product.ImageURLs) {
			helper.SendJSONError(
				w,
				"invalid image urls",
				http.StatusBadRequest,
			)
			return
		}

		if !validateURLs(product.VideoURLs) {
			helper.SendJSONError(
				w,
				"invalid video urls",
				http.StatusBadRequest,
			)
			return
		}

		
		shardIndex := helper.GetShardIndex(product.SKU,int(totalShards))

		shard := &ps.shards[shardIndex]

		shard.mu.RLock()

		_, exists := shard.products[product.SKU]

		shard.mu.RUnlock()

		if exists {
			helper.SendJSONError(
				w,
				"product with sku already exists",
				http.StatusConflict,
			)
			return
		}


		ctx := context.WithValue(
			r.Context(),
			ProductContextKey,
			&product,
		)

		next(w, r.WithContext(ctx))
	})
}