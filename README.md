# Collab Draw 🎨

A real-time, collaborative drawing application built with **Go** and **WebSockets**. This project allows multiple users to draw on a shared canvas simultaneously, with all strokes broadcasted instantly to every connected client.

## Features

- **Real-time Collaboration**: See drawings from other users appear on your screen as they happen.
- **WebSocket Backend**: Powered by Go and the `gorilla/websocket` library for high-concurrency and low-latency communication.
- **HTML5 Canvas**: A simple, interactive drawing interface.
- **Lightweight**: No heavy frontend frameworks—just pure JavaScript and Go.

## Project Structure

- `main.go`: Entry point for the server, handles HTTP routes and WebSocket upgrades.
- `hub.go`: Manages the central state, including client registration, unregistration, and broadcasting messages.
- `index.html`: The frontend drawing interface and WebSocket client logic.

## Getting Started

### Prerequisites

- [Go](https://golang.org/doc/install) (1.16 or later recommended)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/altiusx/collab-draw.git
   cd collab-draw
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the server:
   ```bash
   go run .
   ```

4. Open your browser to `http://localhost:8080`.

### How to Test

To see the collaborative magic in action:
1. Open `http://localhost:8080` in two different browser tabs or different browsers.
2. Draw in one tab.
3. Watch the lines appear automatically in the other tab!

## How It Works

1. **Client**: When a user moves their mouse on the `<canvas>`, the coordinates (`lastX`, `lastY`, `newX`, `newY`) are captured.
2. **WebSocket**: These coordinates are sent as a JSON payload to the `/ws` endpoint.
3. **Hub**: The Go server receives the message and broadcasts it to every other connected WebSocket client.
4. **Broadcast**: Each receiving client parses the JSON and draws the line segment on their local canvas.

## License

[MIT](LICENSE)