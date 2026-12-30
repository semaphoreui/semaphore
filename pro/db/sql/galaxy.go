package sql

import (
	"io"
	"time"

	"github.com/semaphoreui/semaphore/db"
)

// GalaxyStoreImpl is the community stub: the built-in Galaxy server is a Pro feature.
type GalaxyStoreImpl struct {
}

func (d *GalaxyStoreImpl) GetGalaxyCollections() ([]db.GalaxyCollection, error) {
	return []db.GalaxyCollection{}, nil
}

func (d *GalaxyStoreImpl) GetGalaxyCollectionVersions(namespace string, name string) ([]db.GalaxyCollection, error) {
	return []db.GalaxyCollection{}, nil
}

func (d *GalaxyStoreImpl) CreateGalaxyCollection(collection db.GalaxyCollection, archive io.Reader) (db.GalaxyCollection, error) {
	return db.GalaxyCollection{}, db.ErrNotFound
}

func (d *GalaxyStoreImpl) CacheGalaxyCollection(collection db.GalaxyCollection, archive io.Reader, maxBytes int64) (bool, error) {
	return false, nil
}

func (d *GalaxyStoreImpl) ReadGalaxyCollection(collectionID int, w io.Writer) error {
	return db.ErrNotFound
}

func (d *GalaxyStoreImpl) DeleteGalaxyCollection(collectionID int) (db.GalaxyCollection, error) {
	return db.GalaxyCollection{}, db.ErrNotFound
}

func (d *GalaxyStoreImpl) CreateGalaxyTaskToken(taskID int, tokenHash string, expires time.Time) error {
	return db.ErrNotFound
}

func (d *GalaxyStoreImpl) IsGalaxyTaskTokenValid(tokenHash string) (bool, error) {
	return false, nil
}
