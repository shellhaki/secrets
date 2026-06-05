package main

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

type Peer struct {
	Conn *websocket.Conn
	Role string
}

type TransactionRoom struct {
	Creator *Peer
	Joiner  *Peer
}

type SignalMessage struct {
	Action  string          `json:"action"`
	Pass    string          `json:"pass"`
	Payload json.RawMessage `json:"payload"`
}
