# Go Migration

The following tasks outline the incremental steps required to migrate the Node.js server to Go (`server/server.go`).

### 1. Core Server Setup ✅ COMPLETE

- [x] Implement HTTP server in Go (serving static files, health check endpoint)
- [x] Set up CORS and static file serving for the client directory
- [x] Configure environment variables for host/port

**Status:** Go server serves static files, health endpoint, and CORS. Client loads successfully.

### 2. WebSocket/Socket.IO Migration

- Replace Socket.IO with Go's WebSocket library (e.g., gorilla/websocket).
- Implement connection handling, event dispatch, and broadcast logic.
- Port socket event handlers: `join`, `move`, `disconnect`, etc.

### 3. Game Loop & Timing

- Implement game loop with periodic updates (entity/resource updates, broadcasting state).
- Set up interval-based cleanup for stale/disconnected players.

### 4. Config & Constants

- Port all constants from `config.js` to Go (world size, entity/resource/player parameters).

### 5. Logging

- Implement logging utilities with log levels (debug, info, warn, error).

### 6. Math Utilities

- Port math functions: distance, angleTo, normalizeAngle, magnitude, clamp, lerp.

### 7. Quadtree Spatial Index

- Implement quadtree for spatial partitioning and efficient proximity queries.

### 8. Game Entities

- Port entity creation, update logic, energy system, growth/division mechanics.
- Implement entity movement, direction, and cooldowns.

### 9. Planets

- Port planet generation and retrieval logic.

### 10. Resources

- Port resource creation, update, consumption, respawn, and proximity checks.

### 11. Player Management

- Implement player creation, update, removal, persistent position tracking (by fingerprint).
- Handle player energy, movement, and death.

### 12. World State Management

- Implement world manager to coordinate entities, resources, planets, and spatial index.
- Provide methods to get world size, entities, resources, planets.

### 13. Network Handlers

- Port all event handlers for player join, move, disconnect, and state broadcasting.
- Implement timeout cleanup for stale players.

### 14. Integration

- Wire up all modules: game loop, network handlers, world manager, player manager, logging, etc.

### 15. Testing & Validation

- Test each module in isolation.
- Validate game logic, networking, and state synchronization.
