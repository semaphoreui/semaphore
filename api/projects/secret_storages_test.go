package projects

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serveSecretStorage runs the request through the middleware, as the router does.
func (f resourceFixture) serveSecretStorage(method string, storageID int, next http.HandlerFunc) *httptest.ResponseRecorder {
	r, _ := f.request(method, "", nil, map[string]string{"storage_id": strconv.Itoa(storageID)})
	w := httptest.NewRecorder()
	SecretStorageMiddleware(next).ServeHTTP(w, r)
	return w
}

func (f resourceFixture) secretStorageController() *SecretStorageController {
	encryption := server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store)
	keys := server.NewAccessKeyService(f.store, encryption, f.store, f.store)
	return NewSecretStorageController(f.store, server.NewSecretStorageService(f.store, f.store, keys, encryption))
}

func TestSecretStorageMiddleware_FillsTheCredentialsSource(t *testing.T) {
	envSource := db.AccessKeySourceStorageEnv
	envName := "VAULT_TOKEN"
	tests := []struct {
		name       string
		token      *db.AccessKey
		wantSecret string
		wantSource *db.AccessKeySourceStorageType
	}{
		{name: "token kept in the database", token: &db.AccessKey{}},
		{name: "token read from the environment", token: &db.AccessKey{SourceStorageKey: &envName, SourceStorageType: &envSource}, wantSecret: envName, wantSource: &envSource},
		// A storage loses its token when its deletion fails halfway; it must stay reachable.
		{name: "no token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newResourceFixture(t)
			storage, err := f.store.CreateSecretStorage(db.SecretStorage{ProjectID: f.project.ID, Name: "vault", Type: db.SecretStorageTypeVault})
			require.NoError(t, err)
			if tt.token != nil {
				tt.token.Name, tt.token.Type = "token", db.AccessKeyString
				tt.token.ProjectID, tt.token.Owner, tt.token.StorageID = &f.project.ID, db.AccessKeySecretStorage, &storage.ID
				_, err = f.store.CreateAccessKey(*tt.token)
				require.NoError(t, err)
			}

			var served *db.SecretStorage
			w := f.serveSecretStorage(http.MethodGet, storage.ID, func(_ http.ResponseWriter, r *http.Request) {
				got := helpers.GetFromContext(r, "secretStorage").(db.SecretStorage)
				served = &got
			})

			require.NotNil(t, served, "the handler is reached, status %d: %s", w.Code, w.Body.String())
			assert.Equal(t, storage.ID, served.ID)
			assert.Equal(t, tt.wantSecret, served.Secret)
			assert.Equal(t, tt.wantSource, served.SourceStorageType)
		})
	}
}

func TestSecretStorageMiddleware_UnknownStorageIsNotFound(t *testing.T) {
	f := newResourceFixture(t)

	reached := false

	w := f.serveSecretStorage(http.MethodGet, 404, func(http.ResponseWriter, *http.Request) {
		reached = true
	})

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.False(t, reached, "the handler is not reached")
}

func TestRemoveSecretStorage_WithoutCredentialsIsDeleted(t *testing.T) {
	f := newResourceFixture(t)
	storage, err := f.store.CreateSecretStorage(db.SecretStorage{ProjectID: f.project.ID, Name: "vault", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)

	w := f.serveSecretStorage(http.MethodDelete, storage.ID, f.secretStorageController().Remove)

	assert.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	_, err = f.store.GetSecretStorage(f.project.ID, storage.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

func TestRemoveSecretStorage_BoundVariableGroupIsNamedAndNothingIsLost(t *testing.T) {
	f := newResourceFixture(t)
	storage, err := f.store.CreateSecretStorage(db.SecretStorage{ProjectID: f.project.ID, Name: "vault", Type: db.SecretStorageTypeVault})
	require.NoError(t, err)
	token, err := f.store.CreateAccessKey(db.AccessKey{Name: "token", Type: db.AccessKeyString, ProjectID: &f.project.ID, Owner: db.AccessKeySecretStorage, StorageID: &storage.ID})
	require.NoError(t, err)
	_, err = f.store.CreateEnvironment(db.Environment{ProjectID: f.project.ID, Name: "bound", JSON: "{}", SecretStorageID: &storage.ID})
	require.NoError(t, err)
	controller := f.secretStorageController()

	w := f.serveSecretStorage(http.MethodDelete, storage.ID, controller.Remove)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), `variable group \"bound\"`)
	_, err = f.store.GetAccessKey(f.project.ID, token.ID)
	assert.NoError(t, err, "the storage keeps its token")

	// The storage is still served, so the refusal can be acted on.
	w = f.serveSecretStorage(http.MethodGet, storage.ID, controller.GetRefs)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"environments":[{"id":`)
}
