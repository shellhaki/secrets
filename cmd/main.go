package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	activeRooms = make(map[string]*TransactionRoom)
	roomMutex   sync.Mutex
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const serverAddr = ":8080"

func main() {
	http.HandleFunc("/ws", HandleSignal)
	http.Handle("/", http.FileServer(http.Dir("webtest")))
	fmt.Printf("Server running on http://localhost%s...\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, nil))
}
