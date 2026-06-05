package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

func HandleSignal(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	for {
		_, msgbytes, err := conn.ReadMessage()
		if err != nil {
			return
		}

		var msg SignalMessage
		err = json.Unmarshal(msgbytes, &msg)
		if err != nil {
			continue
		}

		roomMutex.Lock()

		switch msg.Action {
		case "create":
			activeRooms[msg.Pass] = &TransactionRoom{
				Creator: &Peer{
					Conn: conn,
					Role: "creator",
				},
			}
			fmt.Printf("Room created with pass: %s\n", msg.Pass)

		case "join":
			room, exists := activeRooms[msg.Pass]
			if exists && room.Joiner == nil {
				room.Joiner = &Peer{
					Conn: conn,
					Role: "joiner",
				}
				fmt.Printf("Bob Joined room: %s \n", msg.Pass)

				notification, _ := json.Marshal(SignalMessage{
					Action: "peer_joined",
				})
				room.Creator.Conn.WriteMessage(websocket.TextMessage, notification)
			}

		case "signal":
			room, exists := activeRooms[msg.Pass]
			if exists {
				if conn == room.Creator.Conn && room.Joiner != nil {
					room.Joiner.Conn.WriteMessage(websocket.TextMessage, msgbytes)
				} else if room.Joiner != nil && conn == room.Joiner.Conn {
					room.Creator.Conn.WriteMessage(websocket.TextMessage, msgbytes)
				}
			}

		case "done":
			room, exists := activeRooms[msg.Pass]
			if exists {
				fmt.Printf("Transaction completed for room %s. Purging resources.\n", msg.Pass)
				if room.Joiner != nil {
					room.Joiner.Conn.WriteMessage(websocket.TextMessage, msgbytes)
					room.Joiner.Conn.Close()
				}
				if room.Creator != nil {
					room.Creator.Conn.Close()
				}
				delete(activeRooms, msg.Pass)
			}
		}

		roomMutex.Unlock()
	}
}
