package internal

import (
	"encoding/json"
	"sync"
	"time"
)
type RateLimitRequest struct {
	UserID  string          `json:"user_id"`
	Payload json.RawMessage `json:"payload"`
}

type Client struct {
	mu       sync.Mutex
	requests []time.Time

	accepted uint64
	rejected uint64

	lastSeen time.Time
}

type RateLimiter struct {
	clients sync.Map

	limit  int
	window time.Duration

	totalAccepted uint64
	totalRejected uint64
}

type Product struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	SKU       string   `json:"sku"`
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

type ProductShard struct {
	Mu sync.RWMutex
	Products map[string]*Product
}



type shard int
const TotalShards shard=32

type ProductListItem struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		SKU        string `json:"sku"`
		ImageCount int    `json:"image_count"`
		VideoCount int    `json:"video_count"`
	}

type MediaRequest struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}