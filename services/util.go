package services

import "google.golang.org/api/iterator"

// isDocIteratorDone returns true when the iterator has no more documents (Done).
// Used after iter.Next() to distinguish "no more docs" from real errors.
func isDocIteratorDone(err error) bool {
	return err == iterator.Done
}
