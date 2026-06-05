package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/marcovanlill/mongodb-demo/backend/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type StudentRepository interface {
	Create(ctx context.Context, student *domain.Student) (*domain.Student, error)
	List(ctx context.Context) ([]domain.Student, error)
	GetByID(ctx context.Context, id string) (*domain.Student, error)
	Update(ctx context.Context, id string, student *domain.Student) (*domain.Student, error)
	Delete(ctx context.Context, id string) error
}

type studentRepository struct {
	collection *mongo.Collection
}

func NewStudentRepository(collection *mongo.Collection) StudentRepository {
	return &studentRepository{collection: collection}
}

func (r *studentRepository) Create(ctx context.Context, student *domain.Student) (*domain.Student, error) {
	// InsertOne creates a new document in the students collection.
	result, err := r.collection.InsertOne(ctx, student)
	if err != nil {
		return nil, fmt.Errorf("insert student: %w", err)
	}

	objectID, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return nil, fmt.Errorf("unexpected inserted id type")
	}

	// Copy the generated ObjectID back onto the model so the API can return it immediately.
	student.ID = objectID

	return student, nil
}

func (r *studentRepository) List(ctx context.Context) ([]domain.Student, error) {
	// Sorting newest first makes the demo easier to follow in the UI.
	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.D{}, findOptions)
	if err != nil {
		return nil, fmt.Errorf("find students: %w", err)
	}
	defer cursor.Close(ctx)

	students := make([]domain.Student, 0)
	if err := cursor.All(ctx, &students); err != nil {
		return nil, fmt.Errorf("decode students: %w", err)
	}

	return students, nil
}

func (r *studentRepository) GetByID(ctx context.Context, id string) (*domain.Student, error) {
	// API route params arrive as strings, so we convert them into MongoDB ObjectIDs here.
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrInvalidStudentID
	}

	var student domain.Student
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&student); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrStudentNotFound
		}

		return nil, fmt.Errorf("find student by id: %w", err)
	}

	return &student, nil
}

func (r *studentRepository) Update(ctx context.Context, id string, student *domain.Student) (*domain.Student, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrInvalidStudentID
	}

	// Use $set so only the supplied fields are updated on the existing document.
	update := bson.M{
		"$set": bson.M{
			"studentNumber": student.StudentNumber,
			"firstName":     student.FirstName,
			"lastName":      student.LastName,
			"email":         student.Email,
			"course":        student.Course,
			"yearLevel":     student.YearLevel,
			"updatedAt":     student.UpdatedAt,
		},
	}

	// Return the updated document so the frontend can refresh without making another read call.
	findOneAndUpdateOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedStudent domain.Student
	if err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objectID},
		update,
		findOneAndUpdateOptions,
	).Decode(&updatedStudent); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrStudentNotFound
		}

		return nil, fmt.Errorf("update student: %w", err)
	}

	return &updatedStudent, nil
}

func (r *studentRepository) Delete(ctx context.Context, id string) error {
	// Delete targets a single document by ObjectID and reports not-found cases cleanly.
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.ErrInvalidStudentID
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("delete student: %w", err)
	}

	if result.DeletedCount == 0 {
		return domain.ErrStudentNotFound
	}

	return nil
}
