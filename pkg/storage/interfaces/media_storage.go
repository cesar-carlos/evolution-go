package storage_interfaces

import "context"

// MediaStorage defines the contract for storing and retrieving media files
type MediaStorage interface {
	// Store saves media and returns a temporary access URL. Treat the URL as a secret.
	Store(ctx context.Context, data []byte, fileName string, contentType string) (string, error)

	// Delete removes the stored media
	Delete(ctx context.Context, fileName string) error

	// GetURL returns a fresh temporary access URL for existing media.
	GetURL(ctx context.Context, fileName string) (string, error)
}
