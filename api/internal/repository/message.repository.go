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

var _ MessageRepository = (*msgRepository)(nil)

type MessageRepository interface {
	Create(ctx context.Context, msg *models.Message) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Message, error)
	FindChatMessages(ctx context.Context, chatID primitive.ObjectID, skip, limit int64) ([]*models.Message, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.MessageStatus) error
	Update(ctx context.Context, id primitive.ObjectID, update bson.M) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	MarkAsRead(ctx context.Context, id, userID primitive.ObjectID) error
	AddReaction(ctx context.Context, msgID, userID primitive.ObjectID, reaction string) error
	RemoveReaction(ctx context.Context, msgID, userID primitive.ObjectID, reaction string) error
	SearchInChat(ctx context.Context, chatID primitive.ObjectID, query string, skip, limit int64) ([]*models.Message, error)
}

type msgRepository struct {
	collection *mongo.Collection
}

func (r *msgRepository) Create(ctx context.Context, msg *models.Message) error {
	msg.CreatedAt = time.Now()
	msg.UpdatedAt = time.Now()
	msg.Status = models.StatusSent
	msg.ReadBy = []primitive.ObjectID{msg.SenderID}
	msg.Reactions = make(map[string][]primitive.ObjectID)
	_, err := r.collection.InsertOne(ctx, msg)
	return err
}

func (r *msgRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Message, error) {
	msg := new(models.Message)
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(msg)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fiber.ErrNotFound
		}
		return nil, err
	}
	return msg, nil
}

func (r *msgRepository) FindChatMessages(ctx context.Context, chatID primitive.ObjectID, skip, limit int64) ([]*models.Message, error) {
	filter := bson.M{
		"chatId":  chatID,
		"deleted": false,
	}
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"createdAt": -1})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var msgs []*models.Message
	for cursor.Next(ctx) {
		msg := new(models.Message)
		if err := cursor.Decode(msg); err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}

	return msgs, nil
}

func (r *msgRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status models.MessageStatus) error {
	_, err := r.collection.UpdateByID(ctx, id, bson.M{"$set": bson.M{"status": status, "updatedAt": time.Now()}})
	return err
}

func (r *msgRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now()
	update["edited"] = true
	_, err := r.collection.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *msgRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateByID(ctx, id,
		bson.M{"$set": bson.M{"deleted": true, "content": "This message was deleted", "updatedAt": true}},
	)
	return err
}

func (r *msgRepository) MarkAsRead(ctx context.Context, msgID, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateByID(ctx, msgID,
		bson.M{
			"$addToSet": bson.M{"readBy": userID},
			"$set": bson.M{
				"status":    models.StatusRead,
				"updatedAt": time.Now(),
			},
		})
	return err
}

func (r *msgRepository) AddReaction(ctx context.Context, msgID, userID primitive.ObjectID, reaction string) error {
	_, err := r.collection.UpdateByID(ctx, msgID, bson.M{
		"$addToSet": bson.M{"reactions." + reaction: userID},
	})
	return err
}

func (r *msgRepository) RemoveReaction(ctx context.Context, msgID, userID primitive.ObjectID, reaction string) error {
	_, err := r.collection.UpdateByID(ctx, msgID, bson.M{
		"$pull": bson.M{"reactions." + reaction: userID},
	})
	return err
}

func (r *msgRepository) SearchInChat(ctx context.Context, chatID primitive.ObjectID, query string, skip, limit int64) ([]*models.Message, error) {
	filter := bson.M{
		"chatId":  chatID,
		"content": bson.M{"$regex": query, "$options": "i"},
		"deleted": false,
	}
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"createdAt": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var msgs []*models.Message
	for cursor.Next(ctx) {
		msg := new(models.Message)
		if err := cursor.Decode(msg); err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}

	return msgs, nil
}
