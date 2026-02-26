package services

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"college-resource-app/models"
	"google.golang.org/api/iterator"
)

const subjectsColl = "subjects"

// SubjectService handles subject creation and lookups.
type SubjectService struct {
	Store *firestore.Client
}

// CreateSubjectInput is the payload for creating a subject.
type CreateSubjectInput struct {
	SubjectName string `json:"subjectName" binding:"required"`
	Department  string `json:"department" binding:"required"`
	Credits     int    `json:"credits"`
}

// Create creates a subject if it does not already exist (by subjectName + department).
//
// WHY this query: We need to enforce "one logical subject per name+department".
// Firestore has no unique constraint, so we do a query: subjects where subjectName==X and department==Y.
// If any doc exists, we return "already exists"; otherwise we add a new document with
// auto-generated ID (subjectId).
func (s *SubjectService) Create(ctx context.Context, teacherID string, in CreateSubjectInput) (string, error) {
	if in.SubjectName == "" || in.Department == "" {
		return "", errors.New("subjectName and department are required")
	}

	q := s.Store.Collection(subjectsColl).
		Where("subjectName", "==", in.SubjectName).
		Where("department", "==", in.Department).
		Limit(1)
	iter := q.Documents(ctx)
	defer iter.Stop()
	_, err := iter.Next()
	if err == nil {
		// Document exists -> duplicate.
		return "", errors.New("subject already exists for this name and department")
	}
	if !isDocIteratorDone(err) {
		return "", err
	}

	ref := s.Store.Collection(subjectsColl).NewDoc()
	_, err = ref.Set(ctx, models.Subject{
		SubjectName: in.SubjectName,
		Department:  in.Department,
		Credits:     in.Credits,
		CreatedBy:   teacherID,
		CreatedAt:   time.Now(),
	})
	if err != nil {
		return "", err
	}
	return ref.ID, nil
}

// GetByID returns a subject by ID (used to validate subject exists when creating offering).
func (s *SubjectService) GetByID(ctx context.Context, subjectID string) (*models.Subject, error) {
	doc, err := s.Store.Collection(subjectsColl).Doc(subjectID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if !doc.Exists() {
		return nil, errors.New("subject not found")
	}
	var sub models.Subject
	if err := doc.DataTo(&sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

// Delete removes a subject. Only the creator (CreatedBy) can delete.
func (s *SubjectService) Delete(ctx context.Context, subjectID, userID string) error {
	sub, err := s.GetByID(ctx, subjectID)
	if err != nil {
		return err
	}
	if sub.CreatedBy != userID {
		return errors.New("only the creator can delete this subject")
	}
	_, err = s.Store.Collection(subjectsColl).Doc(subjectID).Delete(ctx)
	return err
}

// List returns all subjects (for dropdowns; any authenticated user).
func (s *SubjectService) List(ctx context.Context) ([]models.Subject, error) {
	iter := s.Store.Collection(subjectsColl).OrderBy("subjectName", firestore.Asc).Documents(ctx)
	defer iter.Stop()
	var list []models.Subject
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var sub models.Subject
		if err := doc.DataTo(&sub); err != nil {
			return nil, err
		}
		sub.SubjectID = doc.Ref.ID
		list = append(list, sub)
	}
	return list, nil
}
