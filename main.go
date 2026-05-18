package main

import (
	"chess/ws"
	"log"
	"net/http"
)

func main() {
	// Static files
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// WebSocket endpoint
	http.HandleFunc("/ws", ws.ServeWS)

	log.Println("Chess server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
