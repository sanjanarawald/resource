package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	"college-resource-app/models"
	"google.golang.org/api/iterator"
)

const resourcesSubcoll = "resources"
const storagePrefix = "course-resources"
const signedURLExpiry = 1 * time.Hour

// ResourceService handles resource upload (Storage + Firestore metadata) and list.
type ResourceService struct {
	Store         *firestore.Client
	Storage       *storage.Client
	Bucket        string
	Registration  *RegistrationService
}

// signedURL returns a time-limited URL for downloading the object (for private buckets).
func (s *ResourceService) signedURL(ctx context.Context, objectPath string) (string, error) {
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(signedURLExpiry),
	}
	return s.Storage.Bucket(s.Bucket).SignedURL(objectPath, opts)
}

// CreateResourceInput is the payload for uploading a resource (multipart: file + JSON or form).
type CreateResourceInput struct {
	Title       string `json:"title" form:"title" binding:"required"`
	Description string `json:"description" form:"description"`
}

// Create uploads the file to Storage at course-resources/{offeringId}/{resourceId}.{ext}, saves metadata in Firestore,
// and returns the resource with fileURL (signed URL). Caller must ensure user is teacher or registered (enforced in handler).
//
// WHEN Firestore vs Storage:
// - Storage: store the file bytes only. Path = course-resources/{offeringId}/{resourceId}.pdf (or actual extension).
// - Firestore: store metadata (uploadedBy, title, description, fileURL, filePath, fileType, createdAt).
// We generate resourceId in Firestore first (NewDoc), then use that ID for the object name in Storage.
func (s *ResourceService) Create(ctx context.Context, offeringID, userID string, in CreateResourceInput, file io.Reader, contentType, originalFilename string) (*models.Resource, error) {
	if offeringID == "" || in.Title == "" {
		return nil, errors.New("offeringId and title are required")
	}

	ok, err := s.Registration.IsRegisteredOrTeacher(ctx, userID, offeringID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("must be registered or teacher to upload resources")
	}

	ext := filepath.Ext(originalFilename)
	if ext == "" {
		ext = ".bin"
	}
	// Prefer common type to extension mapping for PDF
	if contentType == "application/pdf" {
		ext = ".pdf"
	}

	resourceRef := s.Store.Collection(offeringsColl).Doc(offeringID).Collection(resourcesSubcoll).NewDoc()
	resourceID := resourceRef.ID
	objectPath := fmt.Sprintf("%s/%s/%s%s", storagePrefix, offeringID, resourceID, ext)

	bucket := s.Storage.Bucket(s.Bucket)
	obj := bucket.Object(objectPath)
	w := obj.NewWriter(ctx)
	w.ContentType = contentType
	if _, err := io.Copy(w, file); err != nil {
		_ = w.Close()
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	// Use signed URL so downloads work for private buckets.
	fileURL, err := s.signedURL(ctx, objectPath)
	if err != nil {
		fileURL = fmt.Sprintf("https://storage.googleapis.com/%s/%s", s.Bucket, objectPath)
	}

	res := models.Resource{
		UploadedBy:  userID,
		Title:       in.Title,
		Description: in.Description,
		FileURL:     fileURL,
		FilePath:    objectPath,
		FileType:    contentType,
		CreatedAt:   time.Now(),
	}
	_, err = resourceRef.Set(ctx, res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// List returns all resources for an offering. Only call if user is teacher or registered (enforced in handler).
//
// WHY Firestore only: We need the list of resources (metadata). Actual files are in Storage; we return fileURL
// so the client can download from Storage. No need to touch Storage for listing.
func (s *ResourceService) List(ctx context.Context, offeringID, userID string) ([]models.Resource, error) {
	ok, err := s.Registration.IsRegisteredOrTeacher(ctx, userID, offeringID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("must be registered or teacher to view resources")
	}

	iter := s.Store.Collection(offeringsColl).Doc(offeringID).Collection(resourcesSubcoll).
		OrderBy("createdAt", firestore.Desc).Documents(ctx)
	defer iter.Stop()

	var list []models.Resource
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var r models.Resource
		if err := doc.DataTo(&r); err != nil {
			return nil, err
		}
		r.ResourceID = doc.Ref.ID
		if r.FilePath != "" {
			if signed, err := s.signedURL(ctx, r.FilePath); err == nil {
				r.FileURL = signed
			}
		}
		list = append(list, r)
	}
	return list, nil
}

// Delete removes a resource (Storage object + Firestore doc). Only the uploader can delete.
func (s *ResourceService) Delete(ctx context.Context, offeringID, resourceID, userID string) error {
	if offeringID == "" || resourceID == "" {
		return errors.New("offeringId and resourceId are required")
	}
	ok, err := s.Registration.IsRegisteredOrTeacher(ctx, userID, offeringID)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("must be registered or teacher to manage resources")
	}
	ref := s.Store.Collection(offeringsColl).Doc(offeringID).Collection(resourcesSubcoll).Doc(resourceID)
	doc, err := ref.Get(ctx)
	if err != nil {
		return err
	}
	if !doc.Exists() {
		return errors.New("resource not found")
	}
	var r models.Resource
	if err := doc.DataTo(&r); err != nil {
		return err
	}
	if r.UploadedBy != userID {
		return errors.New("only the uploader can delete this resource")
	}
	if r.FilePath != "" {
		if err := s.Storage.Bucket(s.Bucket).Object(r.FilePath).Delete(ctx); err != nil {
			return err
		}
	}
	_, err = ref.Delete(ctx)
	return err
}
