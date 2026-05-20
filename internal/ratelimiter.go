package internal

import (
	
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

		userID:= r.Header.Get("User-Id")
		 if userID == ""{
			http.Error(w,"User-ID Missing", http.StatusUnauthorized)
			return 
		 }
		  
		cl, _ :=rl.clients.LoadOrStore(userID, &Client{})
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
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		validRequests = append(validRequests,currentTime )
		
		client.requests = validRequests
		client.accepted++
		client.lastSeen = currentTime
		next(w,r)


	}
}