package handler

import (
	"Assignment/helper"
	"Assignment/internal"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type contextKey string

const ProductContextKey contextKey = "product"

func NewProductStore() *ProductStore {

	shards := make([]internal.ProductShard, internal.TotalShards)

	for i := range shards {
		shards[i] = internal.ProductShard{
			Products:make(map[string]*internal.Product),
		}
	}

	return &ProductStore{
		shards: shards,
	}
}

type ProductStore struct {
	shards []internal.ProductShard
}

func (ps ProductStore) ValidationMiddleware(next http.HandlerFunc,) http.HandlerFunc {

	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request,) {

		var product internal.Product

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


		if !helper.ValidateURLs(product.ImageURLs) {
			helper.SendJSONError(
				w,
				"invalid image urls",
				http.StatusBadRequest,
			)
			return
		}

		if !helper.ValidateURLs(product.VideoURLs) {
			helper.SendJSONError(
				w,
				"invalid video urls",
				http.StatusBadRequest,
			)
			return
		}

		
		shardIndex := helper.GetShardIndex(product.SKU,int(internal.TotalShards))

		shard := &ps.shards[shardIndex]

		shard.Mu.RLock()

		_, exists := shard.Products[product.SKU]

		shard.Mu.RUnlock()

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