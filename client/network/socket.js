// Native WebSocket client logic
import { setupNetworkEvents, sendMove, updateNetwork } from "./events.js";

export let socket;

const WS_URL =
  (location.protocol === "https:" ? "wss://" : "ws://") +
  location.hostname +
  ":8080/ws";
socket = new WebSocket(WS_URL);

socket.onopen = () => {
  console.log("WebSocket connected");
  setupNetworkEvents(socket);
};

socket.onmessage = (event) => {
  // Handle incoming messages (adapt as needed)
  try {
    const data = JSON.parse(event.data);
    updateNetwork(data);
  } catch (e) {
    console.log("Received non-JSON message:", event.data);
  }
};

socket.onclose = () => {
  console.log("WebSocket disconnected");
};

export { sendMove, updateNetwork };
