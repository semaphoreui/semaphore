package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/audit/audittest"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	log "github.com/sirupsen/logrus"
)

// fakeEncryptionService implements only DeserializeSecret; calling any other
// method of the embedded nil interface panics, which the tests must not do.
type fakeEncryptionService struct {
	server.AccessKeyEncryptionService
	err error
}

func (f *fakeEncryptionService) DeserializeSecret(key *db.AccessKey) error {
	if f.err != nil {
		return f.err
	}
	key.LoginPassword.Password = "decrypted-token"
	return nil
}

func TestRepositoryController_DecryptRepositoryKey(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		expectedOK     bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:       "key is decrypted in place",
			expectedOK: true,
		},
		{
			name:           "expired key is reported to the user",
			err:            server.ErrAccessKeyExpired,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "The repository's access key has expired",
		},
		{
			name:           "other failures are not shown to the user",
			err:            errors.New("vault at https://vault.internal:8200 is sealed"),
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "Failed to read the repository's access key",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewRepositoryController(nil, &fakeEncryptionService{err: tt.err})
			repo := db.Repository{
				ID:       1,
				SSHKeyID: 2,
				SSHKey:   db.AccessKey{Type: db.AccessKeyLoginPassword},
			}
			w := httptest.NewRecorder()

			ok := c.decryptRepositoryKey(w, &repo)

			assert.Equal(t, tt.expectedOK, ok)
			if tt.expectedOK {
				assert.Equal(t, "decrypted-token", repo.SSHKey.LoginPassword.Password)
				assert.Equal(t, 0, w.Body.Len(), "nothing may be written on success")
				return
			}

			assert.Equal(t, tt.expectedStatus, w.Code)
			var body map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, tt.expectedError, body["error"])
			assert.NotContains(t, w.Body.String(), "vault.internal")
		})
	}
}

func TestWriteRepositoryError(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		expectedStatus int
		expectedError  string
	}{
		{
			name: "git command error is shown to the user",
			err: &db_lib.GitCommandError{
				Command: "ls-remote",
				Detail:  "fatal: Authentication failed for 'https://gitlab.com/group/repo.git/'",
				Err:     errors.New("exit status 128"),
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "git ls-remote: fatal: Authentication failed for 'https://gitlab.com/group/repo.git/'",
		},
		{
			name: "wrapped git command error is shown to the user",
			err: fmt.Errorf("pull: %w", &db_lib.GitCommandError{
				Command: "pull",
				Detail:  "fatal: couldn't find remote ref main",
				Err:     errors.New("exit status 1"),
			}),
			expectedStatus: http.StatusBadRequest,
			expectedError:  "git pull: fatal: couldn't find remote ref main",
		},
		{
			name:           "other errors are not shown to the user",
			err:            errors.New("mkdir /var/lib/semaphore/project_1/repository_2: permission denied"),
			expectedStatus: http.StatusInternalServerError,
			expectedError:  "Failed to load repository files",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			writeRepositoryError(w, tt.err, "Failed to load repository files", log.Fields{"repository_id": 2})

			assert.Equal(t, tt.expectedStatus, w.Code)

			var body map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, tt.expectedError, body["error"])
			assert.NotContains(t, w.Body.String(), "/var/lib/semaphore")
		})
	}
}

// postRepository sends POST /repositories through the middlewares api/router.go puts
// in front of it, so the request passes the real membership and permission checks.
func (f membershipFixture) postRepository(user db.User, projectID int, body string) (*httptest.ResponseRecorder, *audittest.Recorder) {
	router := mux.NewRouter()
	projectUserAPI := router.PathPrefix("/api/project/{project_id}").Subrouter()
	projectUserAPI.Use(ProjectMiddleware, GetMustCanMiddleware(db.CanManageProjectResources))
	projectUserAPI.Path("/repositories").HandlerFunc(AddRepository).Methods(http.MethodPost)

	rec := &audittest.Recorder{}
	r := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/project/%d/repositories", projectID), strings.NewReader(body))
	r = helpers.SetContextValue(r, "store", f.store)
	r = helpers.SetContextValue(r, "user", &user)
	r = helpers.SetContextValue(r, "log_writer", nopLogWriter{})
	r = helpers.SetContextValue(r, "audit", rec)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	return w, rec
}

// TestAddRepository_WritesOnlyToTheProjectOfTheURL reproduces GHSA-q9cq-8j9q-r93m.
//
// The route checks membership and permissions against the project of the URL.
// AddRepository answered 400 to a body naming another project but did not return:
// the key was looked up in the project of the body and the repository was inserted
// there. A manager of one project could so create a repository in a project they are
// not a member of, knowing only the id of one of its keys — and every project has a
// None key.
//
// The test asserts the secure outcome: the case "foreign project and its key in the
// body" fails where the return is missing (2-19-stable up to v2.19.21). The other
// cases describe the boundary around it and pass either way.
func TestAddRepository_WritesOnlyToTheProjectOfTheURL(t *testing.T) {
	const own, foreign = "own", "foreign"
	tests := []struct {
		name        string
		url         string // project of the URL
		body        string // project_id of the body
		key         string // project of ssh_key_id
		wantCode    int
		wantCreated bool
	}{
		{"own project", own, own, own, http.StatusCreated, true},
		{"foreign project and its key in the body", own, foreign, foreign, http.StatusBadRequest, false},
		{"foreign key in the body", own, own, foreign, http.StatusNotFound, false},
		{"foreign project in the URL", foreign, foreign, foreign, http.StatusNotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMembershipFixture(t)
			other, err := f.store.CreateProject(db.Project{Name: "other"})
			require.NoError(t, err)
			_, err = f.store.GetProjectMember(other.ID, f.member.ID)
			require.ErrorIs(t, err, db.ErrNotFound, "the manager must not be a member of the foreign project")
			projects := map[string]db.Project{own: f.project, foreign: other}
			keys := map[string]db.AccessKey{}
			for _, side := range []string{own, foreign} {
				// AddProject gives every project such a key.
				keys[side], err = f.store.CreateAccessKey(db.AccessKey{Name: "None", Type: db.AccessKeyNone, ProjectID: new(projects[side].ID)})
				require.NoError(t, err)
			}
			body := fmt.Sprintf(`{"name":"ops","project_id":%d,"git_url":"https://git.example.com/ops.git","git_branch":"main","ssh_key_id":%d}`,
				projects[tt.body].ID, keys[tt.key].ID)

			w, rec := f.postRepository(f.member, projects[tt.url].ID, body)

			assert.Equal(t, tt.wantCode, w.Code, w.Body.String())
			inForeign, err := f.store.GetRepositories(other.ID, db.RetrieveQueryParams{})
			require.NoError(t, err)
			assert.Empty(t, inForeign, "a repository was created in a project the manager is not a member of")
			inOwn, err := f.store.GetRepositories(f.project.ID, db.RetrieveQueryParams{})
			require.NoError(t, err)
			kinds, err := rec.Kinds()
			require.NoError(t, err)
			if tt.wantCreated {
				require.Len(t, inOwn, 1)
				assert.Equal(t, "ops", inOwn[0].Name)
				assert.Equal(t, []audit.Kind{audit.ResourceRepositoryCreate}, kinds)
				return
			}
			assert.Empty(t, inOwn)
			assert.NotContains(t, w.Body.String(), `"ops"`, "a rejected request must not answer with a repository")
			assert.NotContains(t, kinds, audit.ResourceRepositoryCreate)
		})
	}
}
