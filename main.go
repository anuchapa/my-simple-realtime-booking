package main

import (
	"net/http"
	"simple_realtime/backend"
)


func main() {
	hub := backend.NewHub()
	go hub.Run()
	fs := http.FileServer(http.Dir("./booking_UI"))
	uiMux := http.NewServeMux()
	uiMux.Handle("/", fs)
	go http.ListenAndServe(":8080", uiMux)

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/seat", backend.GetSeat)

	apiMux.HandleFunc("/book", func(w http.ResponseWriter, r *http.Request) {
		backend.BookSeat(hub, w, r)
	})

	apiMux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		backend.SeatHandleWs(hub, w, r)
	})

	go http.ListenAndServe(":5577", apiMux)

	select {}
}
