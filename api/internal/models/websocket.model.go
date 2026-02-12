package models

import (
	"sync"

	"github.com/fasthttp/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WSMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}
type WSClient struct {
	Conn    *websocket.Conn
	UserID  primitive.ObjectID
	Send    chan []byte
	ChatIDs map[primitive.ObjectID]bool
	mu      sync.RWMutex
}
