package internal

import (
	"sync"
	"time"
)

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