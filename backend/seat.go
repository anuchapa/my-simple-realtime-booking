package backend

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type SeatRequest struct {
	Seat_number int `json:"seat_number"`
}

type SeatBookMassage struct {
	Seat_number int  `json:"seat_number"`
	Status      bool `json:"status"`
}

var seat [5][5]bool

func withCROS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
}

func getSeatStatus() []byte {
	json, _ := json.Marshal(seat)
	return json
}

func GetSeat(w http.ResponseWriter, r *http.Request) {
	withCROS(w, r)
	fmt.Println("booked")
	fmt.Fprint(w, string(getSeatStatus()))
}

func BookSeat(h *Hub, w http.ResponseWriter, r *http.Request) {
	withCROS(w, r)
	var seat_request SeatRequest
	err := json.NewDecoder(r.Body).Decode(&seat_request)
	if err != nil {
		http.Error(w, "seat number is requied.", http.StatusBadRequest)
		return
	}

	// seat_id,err := strconv.Atoi(seat_number)
	// if err != nil {
	//     http.Error(w, "Invalid ID format: must be a number", http.StatusBadRequest)
	//     return
	// }
	seat_id := seat_request.Seat_number
	h.boardcast <- seat_id
	//w.Write([]byte(getSeatStatus()))
}

func SeatHandleWs(h *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err, 1)
		return
	}
	fmt.Println("connect success")
	client := &Client{h, conn}
	h.register <- client
}

// func SSE(w http.ResponseWriter, r *http.Request) {
// 	flusher := w.(http.Flusher)

// 	for {
// 		fmt.Fprintln(w, "data: ping\n")
// 		flusher.Flush()
// 		time.Sleep(time.Second)
// 	}
// }

// func Ws(w http.ResponseWriter, r *http.Request) {
// 	fmt.Println("Enter function")

// 	conn, err := upgrader.Upgrade(w, r, nil)

// 	if err != nil {
// 		fmt.Println(err, 1)
// 		return
// 	}
// 	fmt.Println("connect success")
// 	defer conn.Close()

// 	for {
// 		messageType, p, err := conn.ReadMessage()
// 		if err != nil {
// 			fmt.Println(err, 2)
// 			return
// 		} else {
// 			fmt.Println(p)
// 		}
// 		if err := conn.WriteMessage(messageType, p); err != nil {
// 			fmt.Println(err, 3)
// 			return
// 		}
// 	}
// }
