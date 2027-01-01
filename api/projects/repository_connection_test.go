package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/audit/audittest"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newGitRefsServer answers as a git server whose repository has the branch main and the tag v1.0,
// to the user bot with the password s3cr3t only.
func newGitRefsServer(t *testing.T) *httptest.Server {
	t.Helper()
	pkt := func(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login, password, _ := r.BasicAuth()
		if login != "bot" || password != "s3cr3t" {
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		_, _ = w.Write([]byte(pkt("# service=git-upload-pack\n") + "0000" +
			pkt(strings.Repeat("a", 40)+" refs/heads/main\x00agent=test\n") +
			pkt(strings.Repeat("a", 40)+" refs/tags/v1.0\n") + "0000"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (f membershipFixture) postRepositoryTest(user db.User, projectID int, body string) (*httptest.ResponseRecorder, *audittest.Recorder) {
	return f.postRepositoryTestContext(context.Background(), user, projectID, body)
}

func (f membershipFixture) postRepositoryTestContext(ctx context.Context, user db.User, projectID int, body string) (*httptest.ResponseRecorder, *audittest.Recorder) {
	encryption := server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store)
	controller := NewRepositoryController(ssh.KeyInstaller{}, encryption)
	router := mux.NewRouter()
	api := router.PathPrefix("/api/project/{project_id}").Subrouter()
	api.Use(ProjectMiddleware, GetMustCanMiddleware(db.CanManageProjectResources))
	api.Path("/repositories/test").HandlerFunc(controller.TestRepositoryConnection).Methods(http.MethodPost)

	rec := &audittest.Recorder{}
	r := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/project/%d/repositories/test", projectID), strings.NewReader(body)).WithContext(ctx)
	r = helpers.SetContextValue(r, "store", f.store)
	r = helpers.SetContextValue(r, "user", &user)
	r = helpers.SetContextValue(r, "log_writer", nopLogWriter{})
	r = helpers.SetContextValue(r, "audit", rec)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	return w, rec
}

func TestIsRemoteGitURL(t *testing.T) {
	tests := map[string]bool{
		"https://h/ops.git":      true,
		"HTTP://h/ops.git":       true,
		"git://h/ops.git":        true,
		"ssh://git@h:22/ops.git": true,
		"git@h:org/ops.git":      true,
		"host:ops.git":           true,
		"C:ops":                  false,
		`C:..\other\ops`:         false,
		"git@[::1]:ops.git":      true,
		"[::1]:ops.git":          true,
		".":                      false,
		"./ops":                  false,
		"../ops:1":               false,
		"./ops://x":              false,
		"ops":                    false,
		":ops":                   false,
		"/srv/ops":               false,
		`D:\ops`:                 false,
		"file:///srv/ops.git":    false,
		"FILE:///srv/ops.git":    false,
		"ftp://h/ops.git":        false,
		"ext::sh -c id":          false,
	}
	for url, expected := range tests {
		t.Run(url, func(t *testing.T) {
			assert.Equal(t, expected, isRemoteGitURL(db.Repository{GitURL: url}))
		})
	}
}

func TestTestRepositoryConnection(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	f := newMembershipFixture(t)
	util.Config.TmpPath = t.TempDir()
	git := newGitRefsServer(t)

	encryption := server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store)
	keys := server.NewAccessKeyService(f.store, encryption, f.store, f.store)
	createKey := func(projectID int, name, password string) db.AccessKey {
		key, err := keys.Create(db.AccessKey{
			Name: name, Type: db.AccessKeyLoginPassword, ProjectID: &projectID,
			LoginPassword: db.LoginPassword{Login: "bot", Password: password},
		})
		require.NoError(t, err)
		return key
	}
	other, err := f.store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	good := createKey(f.project.ID, "good", "s3cr3t")
	bad := createKey(f.project.ID, "bad", "wr0ng")
	foreign := createKey(other.ID, "foreign", "s3cr3t")

	guest, err := f.store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "guest", Name: "guest", Email: "guest@example.com"}})
	require.NoError(t, err)
	require.NoError(t, f.store.CreateProjectUser(f.project.ID, guest.ID, []int{f.roles[db.ProjectGuest].ID}))

	tests := []struct {
		name   string
		user   db.User
		url    string
		branch string
		key    db.AccessKey
		code   int
		status string
	}{
		{"connected", f.member, git.URL + "/ops.git", "main", good, http.StatusOK, "ok"},
		{"missing branch", f.member, git.URL + "/ops.git", "dev", good, http.StatusOK, "branch_not_found"},
		{"wrong password", f.member, git.URL + "/ops.git", "main", bad, http.StatusOK, "auth_failed"},
		{"key of another project", f.member, git.URL + "/ops.git", "main", foreign, http.StatusNotFound, ""},
		{"user without the permission", guest, git.URL + "/ops.git", "main", good, http.StatusForbidden, ""},
		{"local path", f.member, "/srv/ops", "", good, http.StatusBadRequest, ""},
		{"file url", f.member, "file:///srv/ops.git", "main", good, http.StatusBadRequest, ""},
		{"relative path", f.member, "../repository_1", "", good, http.StatusBadRequest, ""},
		{"option as url", f.member, "--upload-pack=x", "main", good, http.StatusBadRequest, ""},
		{"invalid branch", f.member, git.URL + "/ops.git", "a..b", good, http.StatusBadRequest, ""},
		{"no branch", f.member, git.URL + "/ops.git", "", good, http.StatusOK, "ok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"git_url": tt.url, "git_branch": tt.branch, "ssh_key_id": tt.key.ID})
			require.NoError(t, err)

			w, rec := f.postRepositoryTest(tt.user, f.project.ID, string(body))

			require.Equal(t, tt.code, w.Code, w.Body.String())
			assert.NotContains(t, w.Body.String(), "s3cr3t")
			if tt.status == "" {
				kinds, err := rec.Kinds()
				require.NoError(t, err)
				assert.NotContains(t, kinds, audit.ResourceRepositoryTest)
				return
			}
			refs := `"branches":["main"],"tags":["v1.0"]`
			if tt.status == "auth_failed" {
				refs = `"branches":[],"tags":[]`
			}
			assert.JSONEq(t, `{"status":"`+tt.status+`",`+refs+`}`, w.Body.String())
			event := only(t, rec, audit.ResourceRepositoryTest).Event
			assert.Equal(t, audit.RepositoryTestMetadata{GitURL: tt.url, Status: tt.status}, event.Metadata)
			assert.Equal(t, tt.key.Name, event.Target.Name)
		})
	}

	repos, err := f.store.GetRepositories(f.project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Empty(t, repos, "a test must save nothing")
}

// Both tests end without an answer of the remote and have to be in the audit log.
func TestTestRepositoryConnection_RecordedWithoutAnswer(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	f := newMembershipFixture(t)
	util.Config.TmpPath = t.TempDir()
	encryption := server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store)
	keys := server.NewAccessKeyService(f.store, encryption, f.store, f.store)
	key, err := keys.Create(db.AccessKey{Name: "none", Type: db.AccessKeyNone, ProjectID: &f.project.ID})
	require.NoError(t, err)

	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}))
		defer srv.Close()
		body := fmt.Sprintf(`{"git_url":"%s/ops.git","git_branch":"main","ssh_key_id":%d}`, srv.URL, key.ID)

		_, rec := f.postRepositoryTestContext(ctx, f.member, f.project.ID, body)

		event := only(t, rec, audit.ResourceRepositoryTest).Event
		assert.Equal(t, audit.RepositoryTestMetadata{GitURL: srv.URL + "/ops.git", Status: "canceled"}, event.Metadata)
	})

	t.Run("malformed key of a host mapping", func(t *testing.T) {
		broken, err := f.store.CreateAccessKey(db.AccessKey{Name: "broken", Type: db.AccessKeySSH, ProjectID: &f.project.ID})
		require.NoError(t, err)
		broken.SshKey = db.SshKey{Login: "git", PrivateKey: "not a key"}
		require.NoError(t, encryption.SerializeSecret(&broken))
		broken.OverrideSecret = true
		require.NoError(t, f.store.UpdateAccessKey(broken))
		_, err = f.store.CreateHostConfig(db.HostConfig{
			ProjectID: f.project.ID, Type: db.HostConfigHost, Name: "git.local", SSHKeyID: broken.ID,
		})
		require.NoError(t, err)
		body := fmt.Sprintf(`{"git_url":"http://127.0.0.1:1/ops.git","git_branch":"main","ssh_key_id":%d}`, key.ID)

		w, rec := f.postRepositoryTest(f.member, f.project.ID, body)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		assert.JSONEq(t, `{"status":"failed","branches":[],"tags":[]}`, w.Body.String())
		event := only(t, rec, audit.ResourceRepositoryTest).Event
		assert.Equal(t, "failed", event.Metadata.(audit.RepositoryTestMetadata).Status)
	})
}

func TestGetRepositoryBranches(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	f := newMembershipFixture(t)
	util.Config.TmpPath = t.TempDir()
	git := newGitRefsServer(t)

	encryption := server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store)
	controller := NewRepositoryController(ssh.KeyInstaller{}, encryption)

	for _, tt := range []struct {
		password string
		code     int
	}{
		{"s3cr3t", http.StatusOK},
		{"wr0ng", http.StatusBadRequest},
	} {
		t.Run(tt.password, func(t *testing.T) {
			key, err := server.NewAccessKeyService(f.store, encryption, f.store, f.store).Create(db.AccessKey{
				Name: tt.password, Type: db.AccessKeyLoginPassword, ProjectID: &f.project.ID,
				LoginPassword: db.LoginPassword{Login: "bot", Password: tt.password},
			})
			require.NoError(t, err)
			repo, err := f.store.CreateRepository(db.Repository{
				Name: tt.password, ProjectID: f.project.ID, GitURL: git.URL + "/ops.git", GitBranch: "main", SSHKeyID: key.ID,
			})
			require.NoError(t, err)
			repo, err = f.store.GetRepository(f.project.ID, repo.ID)
			require.NoError(t, err)

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r = helpers.SetContextValue(r, "store", f.store)
			r = helpers.SetContextValue(r, "repository", repo)
			w := httptest.NewRecorder()
			controller.GetRepositoryBranches(w, r)

			require.Equal(t, tt.code, w.Code, w.Body.String())
			if tt.code == http.StatusOK {
				assert.JSONEq(t, `["main"]`, w.Body.String(), "only the branches, without the tag")
			}
		})
	}
}
