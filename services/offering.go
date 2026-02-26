package services

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	"college-resource-app/models"
	"google.golang.org/api/iterator"
)

const offeringsColl = "courseOfferings"

// OfferingService handles course offering creation and lookups.
type OfferingService struct {
	Store   *firestore.Client
	Storage *storage.Client
	Bucket  string
	Subject *SubjectService
}

// CreateOfferingInput is the payload for creating an offering.
type CreateOfferingInput struct {
	SubjectID string `json:"subjectId" binding:"required"`
	Year      int    `json:"year" binding:"required"`
}

// Create creates an offering for a subject in a year. Teacher must own the request (enforced by middleware).
//
// WHY validate subject: Offering references subjectId; we must ensure the subject exists.
// WHY this query: Uniqueness is "one offering per subject per year". Query courseOfferings
// where subjectId==X and year==Y; if any result, return "already exists".
func (o *OfferingService) Create(ctx context.Context, teacherID string, in CreateOfferingInput) (string, error) {
	if in.SubjectID == "" || in.Year <= 0 {
		return "", errors.New("subjectId and valid year are required")
	}

	sub, err := o.Subject.GetByID(ctx, in.SubjectID)
	if err != nil {
		return "", err
	}

	q := o.Store.Collection(offeringsColl).
		Where("subjectId", "==", in.SubjectID).
		Where("year", "==", in.Year).
		Limit(1)
	iter := q.Documents(ctx)
	defer iter.Stop()
	_, err = iter.Next()
	if err == nil {
		return "", errors.New("course offering already exists for this subject and year")
	}
	if !isDocIteratorDone(err) {
		return "", err
	}

	ref := o.Store.Collection(offeringsColl).NewDoc()
	_, err = ref.Set(ctx, models.CourseOffering{
		SubjectID:   in.SubjectID,
		SubjectName: sub.SubjectName,
		Department:  sub.Department,
		TeacherID:   teacherID,
		Year:        in.Year,
		CreatedAt:   time.Now(),
	})
	if err != nil {
		return "", err
	}
	return ref.ID, nil
}

// GetByID returns an offering by ID (for registration and resource checks).
func (o *OfferingService) GetByID(ctx context.Context, offeringID string) (*models.CourseOffering, error) {
	doc, err := o.Store.Collection(offeringsColl).Doc(offeringID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if !doc.Exists() {
		return nil, errors.New("offering not found")
	}
	var off models.CourseOffering
	if err := doc.DataTo(&off); err != nil {
		return nil, err
	}
	return &off, nil
}

// Delete removes an offering and its resources and registrations. Only the teacher who created it can delete.
func (o *OfferingService) Delete(ctx context.Context, offeringID, userID string) error {
	off, err := o.GetByID(ctx, offeringID)
	if err != nil {
		return err
	}
	if off.TeacherID != userID {
		return errors.New("only the teacher who created this offering can delete it")
	}
	// Delete all resources (Storage objects + Firestore docs).
	resIter := o.Store.Collection(offeringsColl).Doc(offeringID).Collection(resourcesSubcoll).Documents(ctx)
	defer resIter.Stop()
	for {
		doc, err := resIter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return err
		}
		var r models.Resource
		if err := doc.DataTo(&r); err == nil && r.FilePath != "" && o.Storage != nil {
			_ = o.Storage.Bucket(o.Bucket).Object(r.FilePath).Delete(ctx)
		}
		if _, err := doc.Ref.Delete(ctx); err != nil {
			return err
		}
	}
	// Delete all registrations.
	regIter := o.Store.Collection(offeringsColl).Doc(offeringID).Collection(registrationsSubcoll).Documents(ctx)
	defer regIter.Stop()
	for {
		doc, err := regIter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return err
		}
		if _, err := doc.Ref.Delete(ctx); err != nil {
			return err
		}
	}
	_, err = o.Store.Collection(offeringsColl).Doc(offeringID).Delete(ctx)
	return err
}

// List returns all offerings with subject name and department for display (any authenticated user).
func (o *OfferingService) List(ctx context.Context) ([]models.CourseOffering, error) {
	iter := o.Store.Collection(offeringsColl).OrderBy("year", firestore.Desc).Documents(ctx)
	defer iter.Stop()
	var list []models.CourseOffering
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var off models.CourseOffering
		if err := doc.DataTo(&off); err != nil {
			return nil, err
		}
		off.OfferingID = doc.Ref.ID
		if off.SubjectName == "" && off.SubjectID != "" {
			if sub, err := o.Subject.GetByID(ctx, off.SubjectID); err == nil {
				off.SubjectName = sub.SubjectName
				off.Department = sub.Department
			}
		}
		list = append(list, off)
	}
	return list, nil
}
