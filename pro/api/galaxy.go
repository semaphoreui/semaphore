package api

import (
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
)

type galaxyControllerImpl struct{}

func NewGalaxyController(
	store db.GalaxyStore,
	subscription pro_interfaces.SubscriptionService,
	upstreamURL string,
	cacheMaxBytes int64,
) pro_interfaces.GalaxyController {
	return &galaxyControllerImpl{}
}

func (c *galaxyControllerImpl) GetCollections(w http.ResponseWriter, r *http.Request) {
	helpers.WriteJSON(w, http.StatusOK, []string{})
}

func (c *galaxyControllerImpl) UploadCollection(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) DeleteCollection(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) TaskTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
}

func (c *galaxyControllerImpl) GetAPIRoot(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) GetCollection(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) GetCollectionVersions(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) GetCollectionVersion(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func (c *galaxyControllerImpl) DownloadCollection(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}
