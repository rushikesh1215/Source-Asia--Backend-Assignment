package internal

import (
	"Assignment/helper"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)


func NewRateLimiter(limit int, window time.Duration) *RateLimiter{
	return &RateLimiter{
		limit: limit,
		window: window,
	}
}

func(rl *RateLimiter) Middleware(next http.HandlerFunc) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){

		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}
		r.Body.Close()

		var reqBody RateLimitRequest
		
		if err := json.Unmarshal(bodyBytes, &reqBody); err != nil {
		 helper.SendJSONError(w, "Invalid JSON format",http.StatusBadRequest )
			return
		}

		if reqBody.UserID == "" {
			helper.SendJSONError(w, "user_id is required and cannot be empty", http.StatusBadRequest)
			return
		}
		
		  
		cl, _ :=rl.clients.LoadOrStore(reqBody.UserID, &Client{})

		client:= cl.(*Client)

		client.mu.Lock()
		defer client.mu.Unlock()

		currentTime:= time.Now()

		windowStart:= currentTime.Add(-rl.window)

		validRequests:=client.requests[:0]
		
		for _, t := range client.requests {
			if t.After(windowStart) {
				validRequests = append(validRequests, t)
			}
		}
		if len(validRequests)>rl.limit{
			client.rejected++
			client.requests=validRequests
			helper.SendJSONError(w, "Too Many Requests",429)
			return
		}
		validRequests = append(validRequests,currentTime )
		
		client.requests = validRequests
		client.accepted++
		client.lastSeen = currentTime
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		next(w,r)


	}
}