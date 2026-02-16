package data

import (
	"context"
	"errors"
	"time"

	"taskmanagement/config"
	"taskmanagement/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func getTaskCollection() (*mongo.Collection, error) {
	if config.Client == nil {
		return nil, errors.New("MongoDB client not initialized")
	}
	return config.Client.Database(config.DBName).Collection("tasks"), nil
}

func GetTasks(userID primitive.ObjectID) ([]models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection, err := getTaskCollection()
	if err != nil {
		return nil, err
	}

	filter := bson.M{"user_id": userID}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []models.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}
func GetTaskByID(taskID string, userID primitive.ObjectID) (models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection, err := getTaskCollection()
	if err != nil {
		return models.Task{}, err
	}

	objID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return models.Task{}, err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	var task models.Task
	err = collection.FindOne(ctx, filter).Decode(&task)
	if err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func CreateTask(task models.Task, userID primitive.ObjectID) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection, err := getTaskCollection()
	if err != nil {
		return nil, err
	}

	task.ID = primitive.NewObjectID()
	task.UserId = userID

	return collection.InsertOne(ctx, task)
}

func UpdateTask(taskID string, userID primitive.ObjectID, update bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection, err := getTaskCollection()
	if err != nil {
		return nil, err
	}

	objID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	return collection.UpdateOne(ctx, filter, bson.M{"$set": update})
}

func DeleteTask(taskID string, userID primitive.ObjectID) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection, err := getTaskCollection()
	if err != nil {
		return nil, err
	}

	objID, err := primitive.ObjectIDFromHex(taskID)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	return collection.DeleteOne(ctx, filter)
}
