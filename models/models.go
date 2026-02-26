package models

import "time"

// User role constants.
const (
	RoleTeacher = "teacher"
	RoleStudent = "student"
)

// User represents a user document in Firestore (users collection).
type User struct {
	Name      string    `json:"name" firestore:"name"`
	Email     string    `json:"email" firestore:"email"`
	Role      string    `json:"role" firestore:"role"`
	Department string   `json:"department" firestore:"department"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
}

// Subject represents a subject document (subjects collection).
type Subject struct {
	SubjectID   string    `json:"subjectId" firestore:"-"` // Set from doc ref when listing
	SubjectName string    `json:"subjectName" firestore:"subjectName"`
	Department  string    `json:"department" firestore:"department"`
	Credits     int       `json:"credits" firestore:"credits"`
	CreatedBy   string    `json:"createdBy" firestore:"createdBy"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
}

// CourseOffering represents an offering document (courseOfferings collection).
type CourseOffering struct {
	OfferingID  string    `json:"offeringId" firestore:"-"`             // Set from doc ref when listing
	SubjectID   string    `json:"subjectId" firestore:"subjectId"`
	SubjectName string    `json:"subjectName" firestore:"subjectName"` // For display when listing
	Department  string    `json:"department" firestore:"department"`   // For display when listing
	TeacherID   string    `json:"teacherId" firestore:"teacherId"`
	Year        int       `json:"year" firestore:"year"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
}

// Registration is a subcollection doc under courseOfferings/{offeringId}/registrations.
type Registration struct {
	RegisteredAt time.Time `json:"registeredAt" firestore:"registeredAt"`
}

// Resource is a subcollection doc under courseOfferings/{offeringId}/resources.
type Resource struct {
	ResourceID  string    `json:"resourceId" firestore:"-"` // Set from doc ref when listing
	UploadedBy  string    `json:"uploadedBy" firestore:"uploadedBy"`
	Title       string    `json:"title" firestore:"title"`
	Description string    `json:"description" firestore:"description"`
	FileURL     string    `json:"fileURL" firestore:"fileURL"`
	FilePath    string    `json:"filePath" firestore:"filePath"`
	FileType    string    `json:"fileType" firestore:"fileType"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
}
