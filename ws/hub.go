package ws

import (
	"chess/game"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Message struct {
	Type    string     `json:"type"`
	Move    *game.Move `json:"move,omitempty"`
	Board   *game.Board `json:"board,omitempty"`
	Turn    string     `json:"turn,omitempty"`
	Color   string     `json:"color,omitempty"`
	Winner  string     `json:"winner,omitempty"`
	Message string     `json:"message,omitempty"`
}

func ServeWS(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room")
	if roomID == "" {
		http.Error(w, "room required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer conn.Close()

	room := game.GetOrCreateRoom(roomID)
	ch := make(chan []byte, 16)

	slot, ok := room.JoinPlayer(ch)
	if !ok {
		conn.WriteJSON(Message{Type: "error", Message: "Room is full"})
		return
	}
	defer room.LeavePlayer(slot)

	color := "white"
	if slot == 1 {
		color = "black"
	}

	// Send initial state to this player
	board := room.Board
	initMsg, _ := json.Marshal(Message{
		Type:  "init",
		Board: &board,
		Turn:  room.Turn,
		Color: color,
	})
	conn.WriteMessage(websocket.TextMessage, initMsg)

	// Notify both if room is full
	if room.IsFull() {
		startMsg, _ := json.Marshal(Message{Type: "start", Message: "Game started!"})
		room.Broadcast(startMsg)
	}

	// Writer goroutine
	done := make(chan struct{})
	go func() {
		defer close(done)
		for data := range ch {
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}()

	// Reader loop
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		if msg.Type == "move" && msg.Move != nil {
			m := *msg.Move
			room.Turn = processMove(room, m, color)
		}
	}

	close(ch)
	<-done
}

func processMove(room *game.Room, m game.Move, color string) string {
	room.Turn = room.Turn // read current
	if room.Turn != color {
		return room.Turn
	}
	if !game.IsValidMove(room.Board, m, color) {
		return room.Turn
	}

	room.Board = game.ApplyMove(room.Board, m)
	winner := game.CheckGameOver(room.Board)

	nextTurn := "black"
	if color == "black" {
		nextTurn = "white"
	}
	room.Turn = nextTurn

	board := room.Board
	if winner != "" {
		room.Turn = ""
		msg, _ := json.Marshal(Message{
			Type:   "gameover",
			Board:  &board,
			Winner: winner,
		})
		room.Broadcast(msg)
		return ""
	}

	msg, _ := json.Marshal(Message{
		Type:  "update",
		Board: &board,
		Turn:  nextTurn,
	})
	room.Broadcast(msg)
	return nextTurn
}
