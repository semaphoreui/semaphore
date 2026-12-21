package projects

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/git"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/server"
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

// decryptRepositoryKey decrypts the repository's access key in place, as the
// task runner does before running git. GetGitURL(true) embeds the login and
// password from repo.SSHKey, and the key loaded from the store holds them
// only encrypted, so without this a login/password repository is queried
// with no credentials at all. It writes the response and returns false when
// the key cannot be used.
func (c *RepositoryController) decryptRepositoryKey(w http.ResponseWriter, repo *db.Repository) bool {
	err := c.encryptionService.DeserializeSecret(&repo.SSHKey)
	if err == nil {
		return true
	}

	fields := log.Fields{
		"context":       "repository",
		"project_id":    repo.ProjectID,
		"repository_id": repo.ID,
		"key_id":        repo.SSHKeyID,
	}

	if errors.Is(err, server.ErrAccessKeyExpired) {
		log.WithFields(fields).Warn("repository access key has expired")
		helpers.WriteError(w, common_errors.NewUserErrorS("The repository's access key has expired"))
		return false
	}

	log.WithError(err).WithFields(fields).Error("failed to decrypt repository access key")
	helpers.WriteErrorStatus(w, "Failed to read the repository's access key", http.StatusInternalServerError)
	return false
}

// hostConfigs loads the credential mappings of the project, so browsing a
// repository reaches a mapped host the same way a task would.
func (c *RepositoryController) hostConfigs(r *http.Request, repo db.Repository) (*ssh.HostConfigInstallation, error) {
	return db_lib.InstallProjectHostConfigs(
		helpers.Store(r), c.encryptionService, repo.ProjectID, task_logger.NopLogger{})
}

func (c *RepositoryController) GetRepositoryBranches(w http.ResponseWriter, r *http.Request) {
	repo := helpers.GetFromContext(r, "repository").(db.Repository)

	if repo.GetType() == db.RepositoryLocal || repo.GetType() == db.RepositoryFile {
		helpers.WriteJSON(w, http.StatusBadRequest, "Wrong repository type: "+repo.GetType())
		return
	}

	if !c.decryptRepositoryKey(w, &repo) {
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
		Logger:      task_logger.NopLogger{},
		HostConfigs: hostConfigs,
	}

	branches, err := git.GetRemoteBranches()

	if err != nil {
		writeRepositoryError(w, err, "Failed to load repository branches", log.Fields{
			"project_id":    repo.ProjectID,
			"repository_id": repo.ID,
		})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, branches)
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
		if !c.decryptRepositoryKey(w, &repo) {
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
			TmpDirName:   fmt.Sprintf("repository_%d_browse_%x", repo.ID, branchHash[:6]),
			Client:       db_lib.CreateDefaultGitClient(c.keyInstaller),
			Logger:       task_logger.DebugLogger{Prefix: fmt.Sprintf("repository_%d_browse", repo.ID)},
			HostConfigs:  hostConfigs,
			ShallowClone: true,
		}

		unlock := c.lockBrowseDir(git.TmpDirName)
		defer unlock()

		if err := git.CloneOrPull(); err != nil {
			writeRepositoryError(w, err, "Failed to load repository files", log.Fields{
				"project_id":    repo.ProjectID,
				"repository_id": repo.ID,
				"branch":        branch,
			})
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
		writeRepositoryError(w, err, "Failed to find playbooks in the repository", log.Fields{
			"project_id":    repo.ProjectID,
			"repository_id": repo.ID,
		})
		return
	}

	helpers.WriteJSON(w, http.StatusOK, playbooks)
}

// writeRepositoryError logs why a repository could not be read for the
// template form and answers the request. A failed git command is for the user
// to fix (URL, credentials, branch), so its redacted stderr is returned. Any
// other error is a server-side problem whose message can name server paths,
// so only the log gets it and the user sees msg.
func writeRepositoryError(w http.ResponseWriter, err error, msg string, fields log.Fields) {
	fields["context"] = "repository"

	var gitErr *db_lib.GitCommandError
	if errors.As(err, &gitErr) {
		log.WithError(gitErr).WithFields(fields).Warn(msg)
		helpers.WriteError(w, common_errors.NewUserError(gitErr))
		return
	}

	log.WithError(err).WithFields(fields).Error(msg)
	helpers.WriteErrorStatus(w, msg, http.StatusInternalServerError)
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
