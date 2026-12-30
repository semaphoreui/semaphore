package db

import (
	"io"
	"time"
)

// GalaxyStore keeps the collections of the built-in Galaxy server and the tokens tasks read them with.
type GalaxyStore interface {
	// GetGalaxyCollections lists every stored version, ordered by name and then newest first.
	GetGalaxyCollections() ([]GalaxyCollection, error)
	// GetGalaxyCollectionVersions lists the stored versions of one collection from both sources.
	GetGalaxyCollectionVersions(namespace string, name string) ([]GalaxyCollection, error)
	// CreateGalaxyCollection stores the version with its archive. A version that is already stored from the
	// same source is a validation error.
	CreateGalaxyCollection(collection GalaxyCollection, archive io.Reader) (GalaxyCollection, error)
	// CacheGalaxyCollection stores a copy of an upstream version. The least recently used copies are removed
	// so that all copies together take at most maxBytes; uploaded collections neither count nor are removed.
	// It stores nothing and returns false when the space cannot be freed without removing a copy in use.
	CacheGalaxyCollection(collection GalaxyCollection, archive io.Reader, maxBytes int64) (bool, error)
	// ReadGalaxyCollection writes the archive to w and protects it from removal by the cache meanwhile. It
	// returns ErrNotFound only before anything is written.
	ReadGalaxyCollection(collectionID int, w io.Writer) error
	DeleteGalaxyCollection(collectionID int) (GalaxyCollection, error)

	// CreateGalaxyTaskToken stores the hash of a token of a task and drops the expired ones.
	CreateGalaxyTaskToken(taskID int, tokenHash string, expires time.Time) error
	// IsGalaxyTaskTokenValid says whether the token is not expired and its task has not finished.
	IsGalaxyTaskTokenValid(tokenHash string) (bool, error)
}
