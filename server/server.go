package main

import (
    "fmt"
    "net/http"
    "os"
    "log"
    "github.com/gorilla/websocket"
    "encoding/json"
    "sync"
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

// WebSocket upgrader
var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true // Allow all origins for now
    },
}

// Player struct
type Player struct {
    Fingerprint string  `json:"fingerprint"`
    X           float64 `json:"x"`
    Y           float64 `json:"y"`
    Angle       float64 `json:"angle"`
    Vx          float64 `json:"vx"`
    Vy          float64 `json:"vy"`
    Radius      float64 `json:"radius"`
}

// Global player registry and connection list
var (
    players      = make(map[*websocket.Conn]*Player)
    playersMutex sync.Mutex
)

// Broadcast players state to all clients
func broadcastPlayers() {
    playersMutex.Lock()
    defer playersMutex.Unlock()
    // Build map of fingerprint -> player
    out := make(map[string]*Player)
    for _, p := range players {
        out[p.Fingerprint] = p
    }
    for conn, p := range players {
        msg := map[string]interface{}{
            "type": "players",
            "data": out,
            "mySocketId": "",
        }
        if p != nil {
            msg["mySocketId"] = p.Fingerprint
        }
        payload, _ := json.Marshal(msg)
        conn.WriteMessage(websocket.TextMessage, payload)
    }
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket upgrade failed: %v", err)
        return
    }
    defer conn.Close()
    log.Printf("WebSocket client connected: %s", r.RemoteAddr)

    var myPlayer *Player

    playersMutex.Lock()
    players[conn] = nil // placeholder until join
    playersMutex.Unlock()

    for {
        _, msg, err := conn.ReadMessage()
        if err != nil {
            log.Printf("WebSocket client disconnected: %s", r.RemoteAddr)
            playersMutex.Lock()
            delete(players, conn)
            playersMutex.Unlock()
            broadcastPlayers()
            break
        }
        var incoming struct {
            Type string          `json:"type"`
            Data json.RawMessage `json:"data"`
        }
        if err := json.Unmarshal(msg, &incoming); err != nil {
            log.Printf("Invalid JSON from client: %s", string(msg))
            continue
        }
        log.Printf("Received message type: %s", incoming.Type)

        switch incoming.Type {
        case "join":
            // Register player
            var joinData struct {
                Fingerprint string `json:"fingerprint"`
            }
            if err := json.Unmarshal(incoming.Data, &joinData); err != nil {
                log.Printf("Invalid join data: %s", string(incoming.Data))
                continue
            }
            myPlayer = &Player{
                Fingerprint: joinData.Fingerprint,
                X:           0,
                Y:           0,
                Angle:       0,
                Vx:          0,
                Vy:          0,
                Radius:      20,
            }
            playersMutex.Lock()
            players[conn] = myPlayer
            playersMutex.Unlock()
            broadcastPlayers()
        case "move":
            // Update player position
            if myPlayer == nil {
                continue
            }
            var moveData struct {
                X      float64 `json:"x"`
                Y      float64 `json:"y"`
                Angle  float64 `json:"angle"`
                Vx     float64 `json:"vx"`
                Vy     float64 `json:"vy"`
                Radius float64 `json:"radius"`
            }
            if err := json.Unmarshal(incoming.Data, &moveData); err != nil {
                log.Printf("Invalid move data: %s", string(incoming.Data))
                continue
            }
            myPlayer.X = moveData.X
            myPlayer.Y = moveData.Y
            myPlayer.Angle = moveData.Angle
            myPlayer.Vx = moveData.Vx
            myPlayer.Vy = moveData.Vy
            myPlayer.Radius = moveData.Radius
            broadcastPlayers()
        default:
            log.Printf("Unknown message type: %s", incoming.Type)
        }
    }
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
    staticDir := "../client"
    fs := http.FileServer(http.Dir(staticDir))

    mux := http.NewServeMux()
    mux.Handle("/health", http.HandlerFunc(healthHandler))

    // WebSocket endpoint
    mux.HandleFunc("/ws", wsHandler)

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
