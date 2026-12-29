package export

import (
	"errors"
	"io"

	"github.com/semaphoreui/semaphore/db"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
)

type galaxyCollection struct {
	db.GalaxyCollection
	// The archive is read from here at restore, so the archives never sit in memory together.
	source db.GalaxyStore
}

func (c galaxyCollection) GetDbKey() EntityKey {
	return NewKeyFromInt(c.ID)
}

// GalaxyCollectionExporter copies the uploaded collections. The cached ones are downloaded again on use.
type GalaxyCollectionExporter struct {
	ValueMap[galaxyCollection]
}

func (e *GalaxyCollectionExporter) load(store db.Store, exporter DataExporter, progress Progress) error {
	source := proFactory.NewGalaxyStore(store)
	collections, err := source.GetGalaxyCollections()
	if err != nil {
		return err
	}

	values := make([]galaxyCollection, 0, len(collections))
	for _, c := range collections {
		if c.Source == db.GalaxyCollectionUpload {
			values = append(values, galaxyCollection{GalaxyCollection: c, source: source})
		}
	}

	return e.appendValues(values, GlobalScope)
}

func (e *GalaxyCollectionExporter) restore(store db.Store, exporter DataExporter, progress Progress) (err error) {
	return e.restoreValues(store, exporter, progress, e)
}

func (e *GalaxyCollectionExporter) restoreValue(val EntityObject[galaxyCollection], store db.Store, exporter DataExporter) (err error) {
	old := val.value

	reader, writer := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = writer.CloseWithError(old.source.ReadGalaxyCollection(old.ID, writer))
	}()

	_, err = proFactory.NewGalaxyStore(store).CreateGalaxyCollection(old.GalaxyCollection, reader)
	// The reader of the old database must not outlive this call, whatever the result.
	_ = reader.CloseWithError(errors.New("the archive is not needed any more"))
	<-done
	return err
}

func (e *GalaxyCollectionExporter) getName() string {
	return GalaxyCollection
}
