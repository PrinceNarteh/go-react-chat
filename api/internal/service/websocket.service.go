package service

import (
	"context"
	"go-react-app/internal/models"
	"go-react-app/internal/repository"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type WebSocketService struct {
	clients    map[primitive.ObjectID]*models.WSClient
	broadcast  chan *models.BroadcastMessage
	register   chan *models.WSClient
	unregister chan *models.WSClient
	repo       *repository.Repository
	mu         sync.RWMutex
}

func NewWebSocketService(repo *repository.Repository) *WebSocketService {
	return &WebSocketService{
		clients:    make(map[primitive.ObjectID]*models.WSClient),
		broadcast:  make(chan *models.BroadcastMessage, 100),
		register:   make(chan *models.WSClient, 100),
		unregister: make(chan *models.WSClient, 100),
		repo:       repo,
	}
}

func (s *WebSocketService) Run() {
	go s.handleMessages()
}

func (s *WebSocketService) handleMessages() {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client.UserID] = client
			s.mu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			// update user status
			s.repo.User.UpdateStatus(ctx, client.UserID, "online")

			// notify contacts
			s.notifyStatusChange(client.UserID, "online")
		}
	}
}
