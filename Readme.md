# **Concurrent In-Memory Rate Limiter & Product Catalog API in Go**(Backend Assignment)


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

( Maximum 5 accepted requests per user_id for fixed 1
minute window. )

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

---

## Part 2- Product catalog with media

# Product Catalog Storage Design

The product catalog is implemented as an in-memory sharded data store for fast concurrent reads/writes and simplified deployment. Products are distributed across shards using a hash of the product SKU/ID, which reduces lock contention by allowing concurrent access to different shards independently.

Each shard internally maintains:

- a thread-safe product map
- shard-level synchronization using `sync.RWMutex`
- O(1) lookup for product retrieval and duplicate SKU validation

This design is suitable for:

- low-latency local development
- lightweight single-instance deployments

## API Endpoints

### Create Product

`POST /api/v1/products`

Creates a new product in the catalog.  
The request passes through validation middleware which validates:

- required fields
- unique SKU
- valid media URLs
- maximum allowed URLs

# Request Body (JSON)

```json
{
  "name": "string (required, non-empty)",
  "sku": "string (required, non-empty, unique)",
  "image_urls": ["optional array of URL strings"],
  "video_urls": ["optional array of URL strings"]
}
```

**Response Body (Json)**

**HttpStatus: 201 Created**
```json
{
  "id": "id will be sku value",
  "name": "",
  "sku": "",
  "image_urls": [],
  "video_urls": []
}
```
**Error Response**
- Duplicate Entry
```json
{
    "status": 409,
    "message": "product with sku already exists"
}
```
- Invalid urls
```json
{
    "status": 400,
    "message": "invalid image urls"
}
```
- Empty Fiels
```json
{
   {
    "status": 400,
    "message": "name is required"
}
}
```
- Urls Limit exceed
```json
{
    "status": 400,
    "message": "maximum 20 image urls allowed"
}
```

---

### List Products

`GET /api/v1/products?limit=&offset=`

Returns paginated products from the catalog.
- Default limit is 10 and offset is 0

**Response Body (Json)**
**HttpStatus: 200 OK**

```json
{
    "limit":   limit,
	"offset":  offset,
	"count":   len(products),
	"products":
    [  {
        "ID":,
		"Name":,
		"SKU":,
		"ImageCount":,
		"VideoCount":,
        }
    ]
}
```

---

### Get Product

`GET /api/v1/products/{id}`

- Returns a single product using its product ID(SKU).  
- Returns `404 Not Found` if the product does not exist.

**Response Body (Json)**
**HttpStatus: 200 OK**
```json
{
    "id": ,
    "name": ,
    "sku": ,
    "image_urls": [],
    "video_urls": []
}

```
**Error Response**
 - Product Not Found
**HttpStatus: 404 Not Found**
```json
{
    "status": 404,
    "message": "product not found"
}
```

---

### Add Product Media

`POST /api/v1/products/{id}/media`

Appends new image/video URLs to an existing product.

Validation includes:

- at least one media array required
- valid HTTP/HTTPS URLs
- maximum URL limits per request

Returns `404 Not Found` if the product does not exist.

**Request Body**
```json
{
"image_urls": ["optional, at least one of image_urls or video_urls required"],
"video_urls": ["optional"]
}
```
**Error Response**
**HttpStatus: 400 Bad Request**
 ```json
{
    "status": 400,
    "message": "at least one url is required"
}
```

```json
{

    "status": 400,
    "message": "invalid request body"
}

```


### Production Architecture

In production environments, the in-memory catalog should be replaced with persistent storage to provide:

- durability
- transactional consistency
- indexing
- horizontal scalability through replicas

Recommended production media architecture:

- product metadata → PostgreSQL
- images/videos → object storage such as S3 or compatible blob storage
- media delivery → CDN layer such as CloudFront for caching and low-latency global delivery

Typical production flow:

### Production Write Flow (Create/Update Product)

- Client sends product/media request
- API service validates request
- Product metadata stored in database
- Images/videos uploaded to object storage (S3)
- Generated media URLs saved in database
- CDN cache optionally invalidated/refreshed

### Production Read Flow (Fetch Product)

- Client requests product data
- API service fetches metadata from PostgreSQL
- Response contains CDN media URLs
- Images/videos served directly from CDN
- CDN fetches from object storage on cache miss
- Cached media returned with low latency


## Future Enhancements

- Introduce standardized API response structures for consistent success/error handling across all endpoints.
- Add distributed caching/rate limiting using Redis.
- Improve pagination with cursor-based pagination for large datasets.

## AI Assistance

AI tools were used during development for architectural brainstorming, concurrency design discussions.