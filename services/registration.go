package services

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"college-resource-app/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const registrationsSubcoll = "registrations"

// RegistrationService handles student registration to offerings.
type RegistrationService struct {
	Store    *firestore.Client
	Offering *OfferingService
}

// Register adds a registration document for the student in the offering's registrations subcollection.
//
// WHY check offering exists: We must ensure the offering exists before writing to its subcollection.
// WHY check duplicate: One registration per student per offering. We use the document ID = studentId,
// so a simple Get on registrations/{studentId} tells us if already registered.
func (r *RegistrationService) Register(ctx context.Context, studentID, offeringID string) error {
	if offeringID == "" {
		return errors.New("offeringId is required")
	}

	_, err := r.Offering.GetByID(ctx, offeringID)
	if err != nil {
		return err
	}

	ref := r.Store.Collection(offeringsColl).Doc(offeringID).Collection(registrationsSubcoll).Doc(studentID)
	doc, err := ref.Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			// Document doesn't exist yet — proceed to create registration below.
		} else {
			return err
		}
	} else if doc.Exists() {
		return errors.New("already registered to this offering")
	}

	_, err = ref.Set(ctx, models.Registration{RegisteredAt: time.Now()})
	return err
}

// IsRegisteredOrTeacher returns true if the user is registered for the offering (or is the teacher).
// Used by resource upload/list to enforce visibility.
func (r *RegistrationService) IsRegisteredOrTeacher(ctx context.Context, userID, offeringID string) (bool, error) {
	off, err := r.Offering.GetByID(ctx, offeringID)
	if err != nil {
		return false, err
	}
	if off.TeacherID == userID {
		return true, nil
	}
	doc, err := r.Store.Collection(offeringsColl).Doc(offeringID).
		Collection(registrationsSubcoll).Doc(userID).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return false, nil
		}
		return false, err
	}
	return doc.Exists(), nil
}
