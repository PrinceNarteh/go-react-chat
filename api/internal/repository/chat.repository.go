package repository

import (
	"context"
	"errors"
	"go-react-app/internal/models"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var _ ChatRepository = (*chatRepository)(nil)

type ChatRepository interface {
	Create(ctx context.Context, chat *models.Chat) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Chat, error)
	FindSingleChat(ctx context.Context, user1, user2 primitive.ObjectID) (*models.Chat, error)
	FindUserChats(ctx context.Context, userID primitive.ObjectID, skip, limit int64) ([]*models.Chat, error)
	FindGroupChats(ctx context.Context, userID primitive.ObjectID) ([]*models.Chat, error)
	Update(ctx context.Context, id primitive.ObjectID, update bson.M) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	AddParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error
	RemoveParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error
	UpdateLastMessage(ctx context.Context, chatID primitive.ObjectID, message *models.Message) error
	IsParticipant(ctx context.Context, chatID, userID primitive.ObjectID) (bool, error)
	FindBroadcastChannels(ctx context.Context) ([]*models.Chat, error)
}

type chatRepository struct {
	collection *mongo.Collection
}

func (r *chatRepository) Create(ctx context.Context, chat *models.Chat) error {
	chat.CreatedAt = time.Now()
	chat.UpdatedAt = time.Now()
	chat.IsActive = true

	_, err := r.collection.InsertOne(ctx, chat)
	return err
}

func (r *chatRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Chat, error) {
	chat := new(models.Chat)
	if err := r.collection.FindOne(ctx, bson.M{"_id": id, "isActive": true}).Decode(chat); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fiber.ErrNotFound
		}
		return nil, err
	}
	return chat, nil
}

func (r *chatRepository) FindSingleChat(ctx context.Context, user1, user2 primitive.ObjectID) (
	*models.Chat, error,
) {
	chat := new(models.Chat)

	if err := r.collection.FindOne(ctx, bson.M{
		"type": models.SingleChat,
		"participants": bson.M{
			"$all": []primitive.ObjectID{user1, user2},
		},
		"isActive": true,
	}).Decode(chat); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}

	return chat, nil
}

func (r *chatRepository) FindUserChats(ctx context.Context, userID primitive.ObjectID, skip, limit int64) ([]*models.Chat, error) {
	filter := bson.M{
		"participants": userID,
		"isActive":     true,
	}
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"updatedAt": -1})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var chats []*models.Chat
	for cursor.Next(ctx) {
		chat := new(models.Chat)
		if err := cursor.Decode(chat); err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}

	return chats, nil
}

func (r *chatRepository) FindGroupChats(ctx context.Context, userID primitive.ObjectID) ([]*models.Chat, error) {
	filter := bson.M{
		"type":         bson.M{"$in": []models.ChatType{models.GroupChat, models.ChannelChat}},
		"participants": userID,
		"isActive":     true,
	}
	opts := options.Find().SetSort(bson.M{"updatedAt": -1})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var chats []*models.Chat
	for cursor.Next(ctx) {
		chat := new(models.Chat)
		if err := cursor.Decode(chat); err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}

	return chats, nil
}

func (r *chatRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now()
	_, err := r.collection.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *chatRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{
		"isActive":  false,
		"updatedAt": time.Now(),
	}})
	return err
}

func (r *chatRepository) AddParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateByID(ctx, chatID, bson.M{"$addToSet": bson.M{"participants": userID}})
	return err
}

func (r *chatRepository) RemoveParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateByID(ctx, chatID, bson.M{"$pull": bson.M{"participants": userID}})
	return err
}

func (r *chatRepository) UpdateLastMessage(ctx context.Context, chatID primitive.ObjectID, message *models.Message) error {
	_, err := r.collection.
		UpdateByID(ctx, chatID, bson.M{
			"$set": bson.M{
				"lastMessage": message,
				"updatedAt":   time.Now(),
			},
		})
	return err
}

func (r *chatRepository) IsParticipant(ctx context.Context, chatID, userID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"_id":          chatID,
		"participants": userID,
		"isActive":     true,
	})
	return count > 0, err
}

func (r *chatRepository) FindBroadcastChannels(ctx context.Context) ([]*models.Chat, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"type": models.ChannelChat, "isActive": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var channels []*models.Chat
	for cursor.Next(ctx) {
		channel := new(models.Chat)
		if err := cursor.Decode(channels); err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}
	return channels, nil
}
