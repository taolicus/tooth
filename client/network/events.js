// Network event handlers
import { State } from "../game/state.js";
import { Player } from "../game/player.js";
import Planets from "../game/planets.js";
import { Camera } from "../game/camera.js";
import { generatePlayerId } from "../utils/player-id.js";
import { setWorldSize } from "../config.js";

export let otherPlayers = {};
export let mySocketId = null;
export let connectionStatus = "connecting"; // 'connecting', 'connected', 'disconnected'
export let playerCount = 1;

export function setupNetworkEvents(socket) {
  socket.addEventListener("open", () => {
    connectionStatus = "connected";
    // Generate player ID and join the game
    const playerId = generatePlayerId();
    console.log("Client fingerprint (playerId):", playerId);
    socket.send(
      JSON.stringify({ type: "join", data: { fingerprint: playerId } })
    );
  });

  socket.addEventListener("close", () => {
    connectionStatus = "disconnected";
  });

  // All server events come through 'message'
  socket.addEventListener("message", (event) => {
    let msg;
    try {
      msg = JSON.parse(event.data);
    } catch (e) {
      console.warn("Non-JSON message:", event.data);
      return;
    }
    switch (msg.type) {
      case "players":
        otherPlayers = { ...msg.data };
        playerCount = Object.keys(otherPlayers).length;
        if (msg.mySocketId) {
          mySocketId = msg.mySocketId;
          console.log("Received mySocketId from server:", mySocketId);
          connectionStatus = "connected";
        }
        break;
      case "entities":
        State.entities.length = 0;
        State.entities.push(...msg.data);
        break;
      case "resources":
        State.setResources(msg.data);
        break;
      case "worldSize":
        setWorldSize(msg.data.width, msg.data.height);
        if (
          !Player.serverPositionReceived &&
          Player.x === 0 &&
          Player.y === 0
        ) {
          Player.x = msg.data.width / 2;
          Player.y = msg.data.height / 2;
          Camera.update(Player.x, Player.y);
        }
        break;
      case "planets":
        Planets.updatePlanets(msg.data);
        break;
      case "playerPosition":
        Player.x = msg.data.x;
        Player.y = msg.data.y;
        Player.angle = msg.data.angle;
        Camera.update(Player.x, Player.y);
        Player.setServerPositionReceived();
        break;
      default:
        console.log("Unknown message type:", msg.type);
    }
  });
}

export function sendMove(socket, playerData) {
  if (State.canSendMove()) {
    socket.send(JSON.stringify({ type: "move", data: playerData }));
  }
}

// Rate limit move events to 20 times per second
let lastMoveSent = 0;
const MOVE_SEND_INTERVAL = 50; // ms
const MOVE_VELOCITY_THRESHOLD = 0.01;

export function updateNetwork(socket, player) {
  const now = performance.now();
  // Only send move if player is moving (manual input or velocity above threshold)
  const isMoving =
    (player.isManualInputActive && player.isManualInputActive()) ||
    Math.abs(player.vx) > MOVE_VELOCITY_THRESHOLD ||
    Math.abs(player.vy) > MOVE_VELOCITY_THRESHOLD;
  if (
    socket &&
    socket.readyState === 1 &&
    isMoving &&
    now - lastMoveSent > MOVE_SEND_INTERVAL
  ) {
    sendMove(socket, {
      x: player.x,
      y: player.y,
      angle: player.angle,
      vx: player.vx,
      vy: player.vy,
      radius: player.radius,
    });
    lastMoveSent = now;
  }
}

// Debugging: Log current players map
log.Printf("Current players map: %v", players);
for (const [conn, p] of Object.entries(players)) {
  if (p != null) {
    log.Printf("Broadcasting mySocketId to client: %s", p.Fingerprint);
  } else {
    log.Printf("Player object is nil for a connection");
  }
}
