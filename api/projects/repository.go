package projects

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/git"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

// RepositoryMiddleware ensures a repository exists and loads it to the context
func RepositoryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		project := helpers.GetFromContext(r, "project").(db.Project)
		repositoryID, ok := helpers.GetIntParamOrAbort("repository_id", w, r)
		if !ok {
			return
		}

		repository, err := helpers.Store(r).GetRepository(project.ID, repositoryID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		r = helpers.SetContextValue(r, "repository", repository)
		next.ServeHTTP(w, r)
	})
}

func GetRepositoryRefs(w http.ResponseWriter, r *http.Request) {
	repo := helpers.GetFromContext(r, "repository").(db.Repository)
	refs, err := helpers.Store(r).GetRepositoryRefs(repo.ProjectID, repo.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, refs)
}

type RepositoryController struct {
	keyInstaller      db_lib.AccessKeyInstaller
	encryptionService db_lib.SecretDeserializer

	// browseLocks serializes requests which share a scratch checkout
	// (scratch dir name -> *sync.Mutex). Without it two concurrent browse
	// requests race on the same directory: one sees the half-made clone of the
	// other, treats it as broken and deletes it from under the running git.
	// The checkout lives on the local disk, so a per-process lock is enough
	// in HA mode: every node browses its own copy.
	browseLocks sync.Map
}

// lockBrowseDir takes the lock of a scratch checkout and returns the function
// which releases it.
func (c *RepositoryController) lockBrowseDir(dirName string) func() {
	mu, _ := c.browseLocks.LoadOrStore(dirName, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	return mu.(*sync.Mutex).Unlock
}

func NewRepositoryController(
	keyInstaller db_lib.AccessKeyInstaller,
	encryptionService db_lib.SecretDeserializer,
) *RepositoryController {
	return &RepositoryController{
		keyInstaller:      keyInstaller,
		encryptionService: encryptionService,
	}
}

// hostConfigs loads the credential mappings of the project, so browsing a
// repository reaches a mapped host the same way a task would.
func (c *RepositoryController) hostConfigs(r *http.Request, repo db.Repository) (*ssh.HostConfigInstallation, error) {
	return db_lib.InstallProjectHostConfigs(
		helpers.Store(r), c.encryptionService, repo.ProjectID, task_logger.NopLogger{})
}

// decryptKey decrypts the secret of the repository key, which the middleware
// loads but leaves encrypted. Without it the git URL is built with no
// credentials. Only the paths which reach a remote need it.
func (c *RepositoryController) decryptKey(w http.ResponseWriter, repo *db.Repository) bool {
	if err := c.encryptionService.DeserializeSecret(&repo.SSHKey); err != nil {
		helpers.WriteError(w, err)
		return false
	}

	return true
}

// remoteRefsTimeout is how long reading the branches and tags of a remote may take.
const remoteRefsTimeout = 15 * time.Second

func (c *RepositoryController) GetRepositoryBranches(w http.ResponseWriter, r *http.Request) {
	repo := helpers.GetFromContext(r, "repository").(db.Repository)

	if repo.GetType() == db.RepositoryLocal || repo.GetType() == db.RepositoryFile {
		helpers.WriteJSON(w, http.StatusBadRequest, "Wrong repository type: "+repo.GetType())
		return
	}

	deadline := time.Now().Add(remoteRefsTimeout)

	if !c.decryptKey(w, &repo) {
		return
	}

	hostConfigs, err := c.hostConfigs(r, repo)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	defer hostConfigs.Destroy()

	git := db_lib.GitRepository{
		Repository:  repo,
		Client:      db_lib.CreateDefaultGitClient(c.keyInstaller),
		HostConfigs: hostConfigs,
		Context:     r.Context(),
		Deadline:    deadline,
	}

	refs, err := git.ListRemoteRefs()

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, refs.Branches)
}

type repositoryTestRequest struct {
	GitURL string `json:"git_url"`
	// GitBranch may be empty, to list the branches before one is chosen.
	GitBranch string `json:"git_branch"`
	SSHKeyID  int    `json:"ssh_key_id"`
}

type repositoryTestResult struct {
	Status db_lib.RemoteStatus `json:"status"`
	// Branches and Tags are empty when the connection failed.
	Branches []string `json:"branches"`
	Tags     []string `json:"tags"`
}

// TestRepositoryConnection connects to a git repository with the settings of the
// request, which need not be saved, and answers whether the branch or the tag is
// there and which branches and tags there are. A test that failed also answers 200.
// The text of git goes only to the server log, as it can hold credentials.
func (c *RepositoryController) TestRepositoryConnection(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	var request repositoryTestRequest
	if !helpers.Bind(w, r, &request) {
		return
	}

	repo := db.Repository{
		// Only the form shows the name, which a test does not need.
		Name:      "test",
		ProjectID: project.ID,
		GitURL:    request.GitURL,
		GitBranch: request.GitBranch,
		SSHKeyID:  request.SSHKeyID,
	}

	toValidate := repo
	if toValidate.GitBranch == "" {
		toValidate.GitBranch = "main"
	}
	if err := toValidate.Validate(); err != nil {
		helpers.WriteError(w, err)
		return
	}

	// A local repository lives on the machine which runs the task, maybe a runner,
	// and the server must not open its own directories for a user.
	if !isRemoteGitURL(repo) {
		helpers.WriteErrorStatus(w, "A local repository can not be tested", http.StatusBadRequest)
		return
	}

	key, err := helpers.Store(r).GetAccessKey(project.ID, request.SSHKeyID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	repo.SSHKey = key

	status, refs, err := c.testConnection(r, repo)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	// A test sends a stored key to a host without saving anything, so without
	// this event nothing would tell.
	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceRepositoryTest,
		Target:    audit.ResourceTarget(audit.TargetCredential, key.ID, key.Name),
		ProjectID: project.ID,
		Metadata: audit.RepositoryTestMetadata{
			GitURL: repo.GetRedactedGitURL(),
			Status: string(status),
		},
	})

	helpers.WriteJSON(w, http.StatusOK, repositoryTestResult{
		Status:   status,
		Branches: emptyIfNil(refs.Branches),
		Tags:     emptyIfNil(refs.Tags),
	})
}

// isRemoteGitURL tells whether git would reach the repository over the network.
func isRemoteGitURL(repo db.Repository) bool {
	switch repo.GetType() {
	case db.RepositoryHTTP, db.RepositoryGit:
		return true
	case db.RepositorySSH:
		if strings.HasPrefix(strings.ToLower(repo.GitURL), "ssh://") {
			return true
		}
		// As git does, take "host:path" for an address only when the colon comes
		// before any slash. "./ops" and "ops" are directories. A double colon after
		// a word, as in "ext::command", names a program.
		host, path, found := strings.Cut(repo.GitURL, ":")
		// A single letter is a drive for git on Windows, "C:ops" too, and the web UI
		// takes it for one everywhere.
		if !found || host == "" || (len(host) == 1 && host != "[") || strings.ContainsAny(host, `/\`) {
			return false
		}
		return !strings.HasPrefix(path, ":") || strings.Contains(host, "[")
	default:
		return false
	}
}

func emptyIfNil(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

// testConnection returns an error only when the test could not be made.
func (c *RepositoryController) testConnection(r *http.Request, repo db.Repository) (db_lib.RemoteStatus, db_lib.RemoteRefs, error) {
	logger := log.WithFields(log.Fields{
		"context":    "repository_test",
		"project_id": repo.ProjectID,
		"key_id":     repo.SSHKeyID,
	})

	// Reading the secrets counts too, they can come from an external storage.
	deadline := time.Now().Add(remoteRefsTimeout)

	if err := c.encryptionService.DeserializeSecret(&repo.SSHKey); err != nil {
		logger.WithError(err).Warn("can not read access key")
		return db_lib.RemoteInvalidKey, db_lib.RemoteRefs{}, nil
	}

	hostConfigs, err := c.hostConfigs(r, repo)
	if err != nil {
		logger.WithError(err).Warn("can not install the host mappings of the project")
		return db_lib.RemoteFailed, db_lib.RemoteRefs{}, nil
	}
	defer hostConfigs.Destroy()

	refs, err := db_lib.GitRepository{
		Repository:  repo,
		Client:      db_lib.CreateDefaultGitClient(c.keyInstaller),
		Logger:      task_logger.NopLogger{},
		HostConfigs: hostConfigs,
		Context:     r.Context(),
		Deadline:    deadline,
	}.ListRemoteRefs()

	var userErr *common_errors.UserVisibleError
	switch {
	case errors.As(err, &userErr):
		return "", refs, err
	case r.Context().Err() != nil:
		// The form was changed or closed. It is not a failure, but the key may have
		// been sent already, so it is still recorded.
		return db_lib.RemoteCanceled, db_lib.RemoteRefs{}, nil
	case err != nil:
		status := db_lib.ClassifyRemoteError(err)
		logger.WithField("status", status).Warn(
			"repository connection test failed: " + db_lib.RedactRemoteError(err, repo))
		return status, refs, nil
	case repo.GitBranch != "" && !refs.Has(repo.GitBranch):
		return db_lib.RemoteBranchNotFound, refs, nil
	default:
		return db_lib.RemoteOK, refs, nil
	}
}

// GetRepositoryPlaybooks returns the list of playbook (.yml/.yaml) file paths,
// relative to the repository root, found in the repository. For git/ssh/https
// repositories it checks out the requested branch (defaulting to the
// repository's configured branch) into a scratch directory before scanning it.
func (c *RepositoryController) GetRepositoryPlaybooks(w http.ResponseWriter, r *http.Request) {
	repo := helpers.GetFromContext(r, "repository").(db.Repository)

	var rootDir string

	if repo.GetType() == db.RepositoryLocal || repo.GetType() == db.RepositoryFile {
		// A local repository is read from disk; its key is never used, so a key
		// that cannot be decrypted must not stop the listing.
		rootDir = repo.GetFullPath(0)
	} else {
		if !c.decryptKey(w, &repo) {
			return
		}

		branch := r.URL.Query().Get("branch")
		if branch == "" {
			branch = repo.GitBranch
		}

		if err := git.ValidateGitBranch(branch, "repository"); err != nil {
			helpers.WriteError(w, err)
			return
		}

		repoCopy := repo
		repoCopy.GitBranch = branch
		// Clone() does a single-branch clone (git clone --branch <branch>), so a
		// scratch checkout can only ever serve the branch it was first cloned
		// with. Key the scratch dir by branch (hashed, since branch names can
		// contain slashes) so each branch gets its own cached checkout instead
		// of failing to check out a branch that was never fetched.
		branchHash := sha1.Sum([]byte(branch))
		hostConfigs, hcErr := c.hostConfigs(r, repo)
		if hcErr != nil {
			helpers.WriteError(w, hcErr)
			return
		}
		defer hostConfigs.Destroy()

		git := db_lib.GitRepository{
			Repository:   repoCopy,
			TmpDirName:   fmt.Sprintf("repository_%d_browse_%x", repo.ID, branchHash[:4]),
			Client:       db_lib.CreateDefaultGitClient(c.keyInstaller),
			Logger:       task_logger.DebugLogger{Prefix: fmt.Sprintf("repository_%d_browse", repo.ID)},
			HostConfigs:  hostConfigs,
			ShallowClone: true,
		}

		unlock := c.lockBrowseDir(git.TmpDirName)
		defer unlock()

		if err := git.CloneOrPull(); err != nil {
			helpers.WriteError(w, err)
			return
		}

		rootDir = git.GetFullPath()
	}

	// From the template being edited, not the repository: one repository serves
	// templates of different apps.
	app := db.TemplateApp(r.URL.Query().Get("app"))

	// What the user has typed so far, when it names a directory: the apps which
	// run a directory list one level at a time.
	playbooks, err := db_lib.FindRepositoryFiles(rootDir, app, r.URL.Query().Get("dir"))

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, playbooks)
}

// GetRepositories returns all repositories in a project sorted by type
func GetRepositories(w http.ResponseWriter, r *http.Request) {
	if repo := helpers.GetFromContext(r, "repository"); repo != nil {
		helpers.WriteJSON(w, http.StatusOK, repo.(db.Repository))
		return
	}

	project := helpers.GetFromContext(r, "project").(db.Project)

	params := helpers.QueryParamsForProps(r.URL, db.RepositoryProps)

	repos, err := helpers.Store(r).GetRepositories(project.ID, params)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, repos)
}

// AddRepository creates a new repository in the database
func AddRepository(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	var repository db.Repository

	if !helpers.Bind(w, r, &repository) {
		return
	}

	if repository.ProjectID != project.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Project ID in body and URL must be the same",
		})
		return
	}

	if err := db.ValidateRepository(helpers.Store(r), &repository); err != nil {
		helpers.WriteError(w, err)
		return
	}

	newRepo, err := helpers.Store(r).CreateRepository(repository)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogCreate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   newRepo.ProjectID,
		ObjectType:  db.EventRepository,
		ObjectID:    newRepo.ID,
		Description: fmt.Sprintf("Repository %s created", repository.GetRedactedGitURL()),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceRepositoryCreate,
		Target:    audit.ResourceTarget(audit.TargetRepository, newRepo.ID, newRepo.Name),
		ProjectID: newRepo.ProjectID,
	})

	helpers.WriteJSON(w, http.StatusCreated, newRepo)
}

// UpdateRepository updates the values of a repository in the database
func UpdateRepository(w http.ResponseWriter, r *http.Request) {
	oldRepo := helpers.GetFromContext(r, "repository").(db.Repository)
	var repository db.Repository

	if !helpers.Bind(w, r, &repository) {
		return
	}

	if repository.ID != oldRepo.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Repository ID in body and URL must be the same",
		})
		return
	}

	if repository.ProjectID != oldRepo.ProjectID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Project ID in body and URL must be the same",
		})
		return
	}

	if err := db.ValidateRepository(helpers.Store(r), &repository); err != nil {
		helpers.WriteError(w, err)
		return
	}

	if err := helpers.Store(r).UpdateRepository(repository); err != nil {
		helpers.WriteError(w, err)
		return
	}

	if oldRepo.GitURL != repository.GitURL {
		util.LogWarning(oldRepo.ClearCache())
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   oldRepo.ProjectID,
		ObjectType:  db.EventRepository,
		ObjectID:    oldRepo.ID,
		Description: fmt.Sprintf("Repository %s updated", repository.GetRedactedGitURL()),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceRepositoryUpdate,
		Target:    audit.ResourceTarget(audit.TargetRepository, oldRepo.ID, repository.Name),
		ProjectID: oldRepo.ProjectID,
	})

	w.WriteHeader(http.StatusNoContent)
}

// RemoveRepository deletes a repository from a project in the database
func RemoveRepository(w http.ResponseWriter, r *http.Request) {
	repository := helpers.GetFromContext(r, "repository").(db.Repository)

	err := helpers.Store(r).DeleteRepository(repository.ProjectID, repository.ID)
	if errors.Is(err, db.ErrInvalidOperation) {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": "Repository is in use",
			"inUse": true,
		})
		return
	}

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	util.LogWarning(repository.ClearCache())

	helpers.EventLog(r, helpers.EventLogDelete, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   repository.ProjectID,
		ObjectType:  db.EventRepository,
		ObjectID:    repository.ID,
		Description: fmt.Sprintf("Repository %s deleted", repository.GetRedactedGitURL()),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceRepositoryDelete,
		Target:    audit.ResourceTarget(audit.TargetRepository, repository.ID, repository.Name),
		ProjectID: repository.ProjectID,
	})

	w.WriteHeader(http.StatusNoContent)
}
