// ws.ts
let socket: WebSocket | null = null;

export const connectWS = (token: string) => {
  socket = new WebSocket(`ws://localhost:8080/ws?token=${token}`);

  socket.onopen = () => {
    console.log("WS connected");
  };

  socket.onclose = () => {
    console.log("WS disconnected");
  };

  socket.onerror = (err) => {
    console.error("WS error:", err);
  };

  socket.onmessage = (event) => {
    const data = JSON.parse(event.data);
    console.log("WS message:", data);
  };
};

export const disconnectWS = () => {
  if (socket) {
    //  notify server BEFORE closing
    socket.send(JSON.stringify({ type: "logout" }));

    socket.close();
    socket = null;
  }
};
// export const disconnectWS = () => {
//   if (socket) {
//     socket.close();
//     socket = null;
//   }
// };