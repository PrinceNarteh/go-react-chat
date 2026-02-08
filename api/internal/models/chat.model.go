package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatType string

const (
	SingleChat  ChatType = "single"
	GroupChat   ChatType = "group"
	ChannelChat ChatType = "channel"
)

type Chat struct {
	BaseModel
	Type         ChatType             `bson:"type" json:"type"`
	Name         string               `bson:"name" json:"name"`
	Description  string               `bson:"description" json:"description"`
	Avatar       string               `bson:"avatar,omitempty" json:"avatar"`
	Participants []primitive.ObjectID `bson:"participants" json:"participants"`
	Admins       []primitive.ObjectID `bson:"admins,omitempty" json:"admins"`
	CreatedBy    primitive.ObjectID   `bson:"createdBy" json:"createdBy"`
	IsActive     bool                 `bson:"isActive" json:"isActive"`
	LastMessage  *Message             `bson:"lastMessage,omitempty" json:"lastMessage"`
}

type ChatMember struct {
	UserID     primitive.ObjectID `bson:"userId" json:"userId"`
	Role       string             `bson:"role" json:"role"`
	Muted      bool               `bson:"muted" json:"muted"`
	MutedUntil time.Time          `bson:"mutedUntil" json:"mutedUntil"`
	JoinedAt   time.Time          `bson:"joinedAt,omitempty" json:"joinedAt"`
}
