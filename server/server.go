package main

import (
    "fmt"
    "net/http"
    "os"
    "log"
)


// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        next.ServeHTTP(w, r)
    })
}

// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}

func main() {
    // Read host/port from environment variables
    host := os.Getenv("HOST")
    if host == "" {
        host = "0.0.0.0"
    }
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    addr := fmt.Sprintf("%s:%s", host, port)

    // Serve static files from client directory
    staticDir := "client"
    fs := http.FileServer(http.Dir(staticDir))

    mux := http.NewServeMux()
    mux.Handle("/health", http.HandlerFunc(healthHandler))

    // Serve index.html for root path
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/" {
            http.ServeFile(w, r, staticDir+"/index.html")
            return
        }
        // Otherwise, serve static files
        fs.ServeHTTP(w, r)
    })

    handler := corsMiddleware(mux)

    log.Printf("Go server running on %s (serving static files from %s)", addr, staticDir)
    if err := http.ListenAndServe(addr, handler); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}
