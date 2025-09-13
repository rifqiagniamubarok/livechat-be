package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	socketio "github.com/googollee/go-socket.io"
	"github.com/googollee/go-socket.io/engineio"
	"github.com/googollee/go-socket.io/engineio/transport"
	"github.com/googollee/go-socket.io/engineio/transport/websocket"
)

func main() {
	opts := &engineio.Options{
		PingTimeout:  20 * time.Second,
		PingInterval: 10 * time.Second,
		Transports: []transport.Transport{
			&websocket.Transport{
				CheckOrigin: func(r *http.Request) bool {
					return true
				},
				},
			},
		}

	server := socketio.NewServer(opts)
	
	server.OnConnect("/", func(s socketio.Conn) error {
		s.SetContext("")
		log.Printf("New connection established - ID: %s\n", s.ID())
		return nil
	})

	server.OnEvent("/", "notice", func(s socketio.Conn, msg string) {
		fmt.Println("notice:", msg)
		s.Emit("reply", "have "+msg)
	})

	server.OnEvent("/chat", "msg", func(s socketio.Conn, msg string) string {
		s.SetContext(msg)
		return "recv " + msg
	})

	server.OnEvent("/", "bye", func(s socketio.Conn) string {
		last := s.Context().(string)
		s.Emit("bye", last)
		s.Close()
		return last
	})

	server.OnError("/", func(s socketio.Conn, e error) {
		log.Printf("Socket Error [%s]: %v\n", s.ID(), e)
	})

	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		log.Printf("Client disconnected [%s]: %s\n", s.ID(), reason)
		// server.Remove(s.ID())
	})

	wrap := func(h http.Handler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Credentials", "false")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			fmt.Printf("Incoming request: %s %s\n", r.Method, r.URL.Path)
			h.ServeHTTP(w, r)
		}
	}

	go func() {
		if err := server.Serve(); err != nil {
			log.Fatalf("socketio serve error: %v\n", err)
		}
	}()
	defer server.Close()

	http.Handle("/socket.io/", wrap(server))
	http.Handle("/", wrap(http.FileServer(http.Dir("./asset"))))

	log.Println("Server starting on http://localhost:8100")
	if err := http.ListenAndServe(":8100", nil); err != nil {
		log.Fatal(err)
	}
}