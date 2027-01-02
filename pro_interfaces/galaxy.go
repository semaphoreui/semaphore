package pro_interfaces

import (
	"net/http"

	"github.com/semaphoreui/semaphore/db"
)

// GalaxyService lets a task use the built-in Galaxy server.
type GalaxyService interface {
	// IssueTaskToken returns a short-lived token the task reads collections with. It fails when the
	// license has no Galaxy server or the server is turned off: the task must not fall back to a public server, where somebody
	// else may own the name of an internal collection.
	IssueTaskToken(task db.Task) (string, error)
}

// GalaxyController serves the built-in Galaxy server.
type GalaxyController interface {
	// The administration API.
	GetCollections(w http.ResponseWriter, r *http.Request)
	UploadCollection(w http.ResponseWriter, r *http.Request)
	DeleteCollection(w http.ResponseWriter, r *http.Request)

	// The subset of the Galaxy v3 API that `ansible-galaxy collection install` calls. It accepts only
	// task tokens; TaskTokenMiddleware checks them.
	TaskTokenMiddleware(next http.Handler) http.Handler
	GetAPIRoot(w http.ResponseWriter, r *http.Request)
	GetCollection(w http.ResponseWriter, r *http.Request)
	GetCollectionVersions(w http.ResponseWriter, r *http.Request)
	GetCollectionVersion(w http.ResponseWriter, r *http.Request)
	DownloadCollection(w http.ResponseWriter, r *http.Request)
}
