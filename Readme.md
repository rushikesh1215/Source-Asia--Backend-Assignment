# **Concurrent In-Memory Rate Limiter & Product Catalog API in Go**
## Why net/http?
This project uses Go’s standard `net/http` package instead of frameworks like Gin or Fiber because the API surface is small and does not require advanced routing or framework abstractions. Using `net/http` keeps the implementation lightweight, dependency-free, and provides better 
understanding/control over middleware, handlers, and request flow.
## Running the Project

### Prerequisites
- Install Go from the official Go website.
- Clone the repository:
```
git clone <repository-url>
```
- Run the application:
 ```
go run cmd/gateway/main.go
```

### Clone the Repository

```bash
git clone <repository-url>
cd <project-folder>