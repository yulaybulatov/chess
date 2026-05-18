package game

import (
	"sync"
)

type Room struct {
	ID      string
	Board   Board
	Turn    string // "white" or "black"
	Players [2]chan []byte // 0=white, 1=black
	Winner  string
	mu      sync.Mutex
}

var (
	rooms   = map[string]*Room{}
	roomsMu sync.Mutex
)

func GetOrCreateRoom(id string) *Room {
	roomsMu.Lock()
	defer roomsMu.Unlock()
	if r, ok := rooms[id]; ok {
		return r
	}
	r := &Room{
		ID:    id,
		Board: NewBoard(),
		Turn:  "white",
	}
	rooms[id] = r
	return r
}

func DeleteRoom(id string) {
	roomsMu.Lock()
	defer roomsMu.Unlock()
	delete(rooms, id)
}

func (r *Room) JoinPlayer(ch chan []byte) (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i < 2; i++ {
		if r.Players[i] == nil {
			r.Players[i] = ch
			return i, true
		}
	}
	return -1, false
}

func (r *Room) LeavePlayer(slot int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Players[slot] = nil
}

func (r *Room) Broadcast(data []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ch := range r.Players {
		if ch != nil {
			select {
			case ch <- data:
			default:
			}
		}
	}
}

func (r *Room) IsFull() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Players[0] != nil && r.Players[1] != nil
}
