package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type (
	MessageType   string
	MessageStatus string
)

const (
	TextMessage   MessageType = "text"
	ImageMessage  MessageType = "image"
	FileMessage   MessageType = "file"
	SystemMessage MessageType = "system"
	VoiceMessage  MessageType = "voice"
	VideoMessage  MessageType = "video"

	StatusSent      MessageStatus = "sent"
	StatusDelivered MessageStatus = "delivered"
	StatusRead      MessageStatus = "read"
)

type Message struct {
	BaseModel
	ChatID    primitive.ObjectID              `bson:"chatId" json:"chatId"`
	SenderID  primitive.ObjectID              `bson:"senderId" json:"senderId"`
	Type      MessageType                     `bson:"type" json:"type"`
	Content   string                          `bson:"content" json:"content"`
	FileURL   string                          `bson:"fileURL,omitempty" json:"fileURL,omitempty"`
	FileSize  int64                           `bson:"fileSize,omitempty" json:"fileSize,omitempty"`
	MimeType  string                          `bson:"mimeType,omitempty" json:"mimeType,omitempty"`
	Status    MessageStatus                   `bson:"status" json:"status"`
	Edited    bool                            `bson:"edited" json:"edited"`
	Deleted   bool                            `bson:"deleted" json:"deleted"`
	ReadBy    []primitive.ObjectID            `bson:"readBy" json:"readBy"`
	Reactions map[string][]primitive.ObjectID `bson:"reactions" json:"reactions"`
	ParentID  *primitive.ObjectID             `bson:"parentId" json:"parentId"`
}

type BroadcastMessage struct {
	ChatID  primitive.ObjectID
	Message []byte
}
