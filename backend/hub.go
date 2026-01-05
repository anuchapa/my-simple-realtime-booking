package backend

import (
	"fmt"
	"github.com/gorilla/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
}

type Hub struct {
	client     map[*Client]bool
	register   chan *Client
	unregister chan *Client
	boardcast  chan int
}

func NewHub() *Hub {
	return &Hub{
		client:     make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		boardcast:  make(chan int),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.client[client] = true
		case client := <-h.unregister:
			if _, ok := h.client[client]; ok {
				delete(h.client, client)
				client.conn.Close()
			}
		case seat_id := <-h.boardcast:
			row_index := (seat_id - 1) / 5
			col_index := (seat_id - 1) % 5
			seat[row_index][col_index] = !seat[row_index][col_index]
			for client := range h.client {
				// fmt.Println(getSeatStatus())
				response := SeatBookMassage{Seat_number: seat_id, Status: seat[row_index][col_index]}
				if err := client.conn.WriteJSON(response); err != nil {
					fmt.Println(err)
					h.unregister <- client
					continue
				}
			}
		}

	}
}
