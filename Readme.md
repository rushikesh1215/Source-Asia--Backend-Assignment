# **Concurrent In-Memory Rate Limiter & Product Catalog API in Go**
## Why net/http?
This project uses Go’s standard `net/http` package instead of frameworks like Gin or Fiber because the API surface is small and does not require advanced routing or framework abstractions. Using `net/http` keeps the implementation lightweight, dependency-free, and provides better 
understanding/control over middleware, handlers, and request flow.
## Running the Project

### Prerequisites
- Install Go from the official Go website.
- Clone the Repository
```bash
git clone <repository-url>
cd <project-folder>
```
- Run the application: 
```
go run cmd/main.go
```
- Server will start on localhost:3000.
---
# **Part 1** 
## Rate Limiting Design

This project uses the Sliding Window algorithm for rate limiting because it provides stricter and fairer request control compared to fixed-window approaches, preventing burst traffic at window boundaries.

The rate limiter is implemented fully in-memory using `sync.Map`, where each user ID maps to its own client state containing request timestamps, counters, and a dedicated mutex. This minimizes lock contention by allowing concurrent processing across different users while maintaining thread safety.

Statistics such as accepted and rejected requests are tracked using per-user counters along with lightweight global counters for monitoring limiter activity.

## Routes

### POST `http://localhost:3000/request`

Protected endpoint wrapped with rate limiting middleware.
## Request Body
```json
{
"user_id": "string (required, non-empty)",
"payload": "any JSON value (required)"
}
```

 ## Success Response
 ```json
{
    "status": 200,
    "message": "Request Accepted"
}
```

## Error Response
```json
{
    "status":  ,
    "message": 
}
```
Example
```
{
    "status": 429,
    "message": "Too Many Requests"
}
```
```
{
    "status": 400,
    "message": "user_id is required and cannot be empty"
}
```

## GET `http://localhost:3000/stats/{id}`

Returns rate limiting statistics for a specific user.
 ## Success Response
```json
{
    "accepted_requests_current_window": ,
    "rejected_requests_total": 
}
```
## Error Response
```json
{
    "status": ,
    "message": 
}
```
Example
```json
{
    "status": 404,
    "message": "user not found"
}
```

## Current Limitations

- **No Persistence**  
  All rate limiting data is stored in memory, so counters and request history are lost when the service restarts.

- **Single Instance Only**  
  The limiter works only within a single process. In a distributed or multi-instance deployment, each instance would maintain separate limits for the same user.

- **Potential Memory Growth**  
  Inactive users remain in memory unless explicitly cleaned up, which can lead to increasing memory usage over time.

- **No Distributed Rate Limiting**  
  Since state is local to the process, global rate limiting across Kubernetes pods or multiple servers is not supported. A centralized store would be required for distributed coordination.