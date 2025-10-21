# Setup Guide: Building a Production-Ready Go HTTP Server with Gin

This guide walks you through building a robust Go HTTP server using the Gin framework, explaining each component and the architecture decisions behind it.

## Table of Contents

1. Prerequisites
2. Project Initialization
3. Core Application Structure
4. Building the Gin HTTP Server
5. Adding Gin Middleware
6. Implementing Gin Handlers
7. Build Metadata
8. Build Automation with Make
9. CI/CD Setup
10. Testing the Application

---

## Prerequisites

### Required Software

- **Go**: Version 1.21 or higher
  ```bash
  go version
  brew install go # macOS
  # Or follow official instructions for Linux/Windows
  ```

- **Git**: For version control
  ```bash
  git --version
  ```

- **Gin**: Added as a Go module dependency
  ```bash
  go get github.com/gin-gonic/gin
  ```

### Optional Development Tools

These will be installed via `make install-tools`:
- `golangci-lint` - Comprehensive linting
- `gosec` - Security scanning
- `goreleaser` - Release automation

---

## Core Application Structure

The project follows a simple, flat structure suitable for small-to-medium Gin applications:

```
go-demo/
├── main.go           # Gin server setup, configuration, and lifecycle
├── handlers.go       # Gin route handlers
├── middleware.go     # Gin middleware functions
├── types.go          # Build metadata
├── go.mod            # Go module definition
├── Makefile          # Build automation
├── .goreleaser.yml   # Release configuration
└── .github/
    └── workflows/
        ├── ci.yml        # Continuous integration
        └── release.yml   # Release automation
```

**Design Philosophy:**
- **Single package**: For small projects, avoiding premature abstraction
- **Separation of concerns**: Different files for different responsibilities
- **Gin for routing and middleware**: Fast, expressive, and production-ready

---

## Building the Gin HTTP Server

### Step 3: Create `types.go`

Start with build metadata:

```go
package main

// Build info set via -ldflags at build time (optional).
var (
    buildVersion = "dev"
    buildCommit  = ""
    buildTime    = ""
)
```

**Key Concepts:**
- **Build variables**: Injected at compile time for version tracking

### Step 4: Create `main.go`

The heart of the Gin application:

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
)

const (
    serverPort        = ":8080"
    shutdownTimeout   = 10 * time.Second
    readHeaderTimeout = 2 * time.Second
    readTimeout       = 5 * time.Second
    writeTimeout      = 10 * time.Second
    idleTimeout       = 60 * time.Second
    maxHeaderBytes    = 1 << 20 // 1MB
)

var newRunContext = func() (context.Context, context.CancelFunc) {
    return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func main() {
    ctx, cancel := newRunContext()
    defer cancel()

    gin.SetMode(gin.DebugMode) // Use gin.ReleaseMode in production

    router := gin.New()

    // Apply middleware
    router.Use(recoverMiddleware())
    router.Use(loggingMiddleware())

    // Setup routes
    router.GET("/", hello)
    router.GET("/health", health)
    router.GET("/version", version)

    srv := &http.Server{
        Addr:              serverPort,
        Handler:           router,
        ReadHeaderTimeout: readHeaderTimeout,
        ReadTimeout:       readTimeout,
        WriteTimeout:      writeTimeout,
        IdleTimeout:       idleTimeout,
        MaxHeaderBytes:    maxHeaderBytes,
    }

    go func() {
        log.Printf("Listening on port %s", serverPort)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()

    <-ctx.Done()
    log.Println("shutdown signal received")

    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
    defer shutdownCancel()

    if err := srv.Shutdown(shutdownCtx); err != nil {
        log.Printf("graceful shutdown failed: %v", err)
    }
    log.Println("server stopped")
}
```

**Architecture Decisions:**

1. **Constants for Configuration**: All timeouts and limits defined upfront
2. **Graceful Shutdown**: Uses `signal.NotifyContext` to catch SIGINT/SIGTERM
3. **Context Management**: Application context tied to OS signals
4. **Server in Goroutine**: Allows main goroutine to wait for shutdown signals
5. **Gin Middleware**: Applied in order (recover → logging → handlers)

---

## Adding Gin Middleware

### Step 5: Create `middleware.go`

Gin middleware functions add cross-cutting concerns:

```go
package main

import (
    "log"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
)

// loggingMiddleware adds request logging with timings.
func loggingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        dur := time.Since(start)
        status := c.Writer.Status()
        log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, status, dur)
    }
}

// recoverMiddleware protects the server from panics in handlers.
func recoverMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if rec := recover(); rec != nil {
                log.Printf("panic recovered: %v", rec)
                c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
                    "error": http.StatusText(http.StatusInternalServerError),
                })
            }
        }()
        c.Next()
    }
}
```

**Gin Middleware Patterns:**

1. **Logging Middleware**:
   - Records HTTP method, path, status code, and duration
   - Uses Gin's context and response writer
   - Applied to every request for observability

2. **Recovery Middleware**:
   - Catches panics to prevent server crashes
   - Logs panic details for debugging
   - Returns 500 error to client
   - Should be outermost middleware

---

## Implementing Gin Handlers

### Step 6: Create `handlers.go`

Gin handlers respond to specific routes:

```go
package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func hello(c *gin.Context) {
    c.String(http.StatusOK, "Hello from Sevalla")
}

func health(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "ok",
    })
}

func version(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "version": buildVersion,
        "commit":  buildCommit,
        "built":   buildTime,
    })
}
```

**Gin Handler Best Practices:**

1. **Hello Handler** (`/`):
   - Simple text response using `c.String()`
2. **Health Handler** (`/health`):
   - JSON response for monitoring systems using `c.JSON()`
3. **Version Handler** (`/version`):
   - Exposes build metadata as JSON using `c.JSON()`

---

## Build Metadata

See `types.go` for build variables injected at compile time. These are used in the `/version` endpoint for debugging and release tracking.

---

## Testing the Application

```bash
# Install development tools
make install-tools

# Run all CI checks locally
make ci

# Run in development mode
make dev
```

The server should start on `http://localhost:8080`.

### Test Endpoints

```bash
# Test hello endpoint
curl http://localhost:8080/
# Expected: Hello from Sevalla

# Test health endpoint
curl http://localhost:8080/health
# Expected: {"status":"ok"}

# Test version endpoint
curl http://localhost:8080/version
# Expected: {"version":"dev","commit":"","built":""}
```

---

## Summary

You now have a production-ready Go HTTP server using Gin with:

✅ **Clean Architecture**: Organized, maintainable code structure  
✅ **Production Safety**: Graceful shutdown, timeouts, panic recovery  
✅ **Observability**: Request logging and version endpoints  
✅ **Build Automation**: Comprehensive Makefile for all tasks  
✅ **CI/CD**: Automated testing, linting, and releases  
✅ **Cross-Platform**: Builds for Linux, macOS, Windows  
✅ **Security**: Automated security scanning  
✅ **Quality**: Linting, testing, coverage reporting  

**Happy Coding! 🚀**
