package notifier

import (
	"encoding/json"
	"log"
	"sync"
)

// Message is what gets broadcast to all SSE clients
type Message struct {
	Type string      `json:"type"` // "new_job" | "updated_job" | "applied" | "crawl_progress" | "crawl_done"
	Data interface{} `json:"data"`
}

type client chan []byte

// Broadcaster fan-outs messages to all connected SSE clients
type Broadcaster struct {
	mu      sync.RWMutex
	clients map[client]struct{}
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{clients: make(map[client]struct{})}
}

func (b *Broadcaster) Subscribe() client {
	ch := make(client, 32)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *Broadcaster) Unsubscribe(ch client) {
	b.mu.Lock()
	delete(b.clients, ch)
	b.mu.Unlock()
	close(ch)
}

func (b *Broadcaster) Send(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("notifier: marshal error: %v", err)
		return
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.clients {
		select {
		case ch <- data:
		default:
			// slow client — drop
		}
	}
}
