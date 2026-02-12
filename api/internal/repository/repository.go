// Package repository
package repository

import "go.mongodb.org/mongo-driver/mongo"

type Repository struct {
	Chat    ChatRepository
	Message MessageRepository
	User    UserRespository
}

func NewRepositories(db *mongo.Database) *Repository {
	return &Repository{
		Chat:    &chatRepository{collection: db.Collection("chats")},
		Message: &msgRepository{collection: db.Collection("messages")},
		User:    &userRepository{collection: db.Collection("users")},
	}
}
