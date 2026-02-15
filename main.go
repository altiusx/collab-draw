package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// The Upgrader is a 'translator'—it upgrades a standard HTTP request
// to the persistent WebSocket protocol.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Essential for local testing
}

func main() {
	// init hub
	hub := newHub()

	// run hub's central loop in a separate goroutine
	go hub.run()

	// set up endpoint for drawing data
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleConnections(hub, w, r)
	})

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func handleConnections(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// upgrade the initial GET request to a websocket
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}

	// register new client with the hub
	hub.register <- ws

	// continuous loop to listen for incoming drawing data from user
	go func() {
		defer func() {
			hub.unregister <- ws
			ws.Close()
		}()

		for {
			// read msg ie (x,y) coordinates from the browser
			_, message, err := ws.ReadMessage()
			if err != nil {
				log.Printf("error: %v", err)
				break
			}
			// send message to the hub to be broadcast to all other clients
			hub.broadcast <- message
		}
	}()
}
