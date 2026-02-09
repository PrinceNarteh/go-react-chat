// Package repository
package repository

import "go.mongodb.org/mongo-driver/mongo"

type Repository struct {
	User UserRespository
}

func NewRepositories(db *mongo.Database) *Repository {
	return &Repository{
		User: &userRepository{collection: db.Collection("users")},
	}
}
