package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("Failed to upgrade connection: %v", err)
			return
		}
		defer conn.Close()

		client := &Client{
			conn:  conn,
			tasks: make(map[string]*PollingTask),
		}
		defer client.stopAllTasks()

		log.Println("Client connected")

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("Client disconnected: %v", err)
				break
			}

			var cmdType struct {
				Command string `json:"command"`
			}

			if err := json.Unmarshal(message, &cmdType); err != nil {
				log.Printf("Failed to parse command: %v", err)
				continue
			}

			switch cmdType.Command {
			case "start":
				var startCmd StartCommand
				if err := json.Unmarshal(message, &startCmd); err != nil {
					log.Printf("Failed to parse start command: %v", err)
					continue
				}
				log.Printf("Starting polling task: %s", startCmd.ID)
				client.startPolling(startCmd)

			case "stop":
				var stopCmd StopCommand
				if err := json.Unmarshal(message, &stopCmd); err != nil {
					log.Printf("Failed to parse stop command: %v", err)
					continue
				}
				log.Printf("Stopping polling task: %s", stopCmd.ID)
				client.stopPolling(stopCmd.ID)

			default:
				log.Printf("Unknown command: %s", cmdType.Command)
			}
		}
	})

	port := ":8080"
	log.Printf("WebSocket polling server starting on %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
