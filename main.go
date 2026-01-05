package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Client connected")

	// Goroutine that sends a message every 1 second
	go func() {
		for {
			time.Sleep(1 * time.Second)

			err := conn.WriteMessage(websocket.TextMessage, []byte("Server heartbeat every 1 second"))
			if err != nil {
				fmt.Println("Client disconnected")
				return
			}
		}
	}()
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/ws", wsHandler)

	fmt.Println("WebSocket server running on:" + port + "/ws")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
