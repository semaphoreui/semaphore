package db_lib

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"

	ssh2 "golang.org/x/crypto/ssh"
)

type GoGitClient struct {
	keyInstaller AccessKeyInstaller
}

type ProgressWrapper struct {
	Logger task_logger.Logger
}

func (t ProgressWrapper) Write(p []byte) (n int, err error) {
	s := string(p)

	if strings.HasPrefix(s, "Counting objects:") || strings.HasPrefix(s, "Compressing objects:") {
		return len(p), nil
	}

	t.Logger.Log(string(p))
	return len(p), nil
}

func (c GoGitClient) getAuthMethod(r GitRepository) (transport.AuthMethod, error) {
	// go-git speaks the protocols itself and reads neither the generated ssh
	// config nor the git rewrites, and every remote operation comes through here.
	// Failing is better than ignoring the mappings and reaching the host with the
	// repository credential instead.
	if r.HostConfigs != nil {
		return nil, common_errors.NewUserErrorS(
			"host config mappings are not supported by the go_git client, use git_client: cmd_git")
	}

	switch r.Repository.SSHKey.Type {
	case db.AccessKeySSH:

		install, err := c.keyInstaller.Install(r.Repository.SSHKey, db.AccessKeyRoleGit, r.Logger)
		if err != nil {
			return nil, err
		}

		defer install.Destroy() //nolint:errcheck

		var sshKeyBuff = r.Repository.SSHKey.SshKey.PrivateKey

		if r.Repository.SSHKey.SshKey.Login == "" {
			r.Repository.SSHKey.SshKey.Login = "git"
		}

		publicKey, sshErr := ssh.NewPublicKeys(r.Repository.SSHKey.SshKey.Login, []byte(sshKeyBuff), r.Repository.SSHKey.SshKey.Passphrase)

		if sshErr != nil {
			return nil, sshErr
		}
		publicKey.HostKeyCallback = ssh2.InsecureIgnoreHostKey()

		return publicKey, sshErr
	case db.AccessKeyLoginPassword:
		password := &http.BasicAuth{
			Username: r.Repository.SSHKey.LoginPassword.Login,
			Password: r.Repository.SSHKey.LoginPassword.Password,
		}

		return password, nil
	case db.AccessKeyNone:
		return nil, nil
	default:
		return nil, errors.New("unsupported auth method")
	}
}

func openRepository(r GitRepository, targetDir GitRepositoryDirType) (*git.Repository, error) {

	var dir string

	switch targetDir {
	case GitRepositoryTmpPath:
		dir = util.Config.GetProjectTmpDir(r.Repository.ProjectID)
	case GitRepositoryFullPath:
		dir = r.GetFullPath()
	default:
		panic("unknown Repository directory type")
	}

	return git.PlainOpen(dir)
}

func (c GoGitClient) Clone(r GitRepository) error {
	r.Logger.Log("Cloning Repository " + r.Repository.GetRedactedGitURL())

	authMethod, authErr := c.getAuthMethod(r)

	if authErr != nil {
		return authErr
	}

	cloneOpt := &git.CloneOptions{
		URL:               r.Repository.GetGitURL(false),
		Progress:          ProgressWrapper{r.Logger},
		RecurseSubmodules: git.DefaultSubmoduleRecursionDepth,
		ReferenceName:     plumbing.NewBranchReferenceName(r.Repository.GitBranch),
		Auth:              authMethod,
	}

	if r.ShallowClone {
		cloneOpt.Depth = 1
	}

	ctx, cancel := r.deadlineContext()
	defer cancel()

	_, err := git.PlainCloneContext(ctx, r.GetFullPath(), false, cloneOpt)
	if err != nil {
		r.Logger.Log("Unable to clone repository: " + err.Error())
	}

	return err
}

func (c GoGitClient) Pull(r GitRepository) error {
	r.Logger.Log("Updating Repository " + r.Repository.GetRedactedGitURL())

	rep, err := openRepository(r, GitRepositoryFullPath)
	if err != nil {
		return err
	}

	wt, err := rep.Worktree()
	if err != nil {
		return err
	}

	authMethod, authErr := c.getAuthMethod(r)
	if authErr != nil {
		return authErr
	}

	ctx, cancel := r.deadlineContext()
	defer cancel()

	// Pull the latest changes from the origin remote and merge into the current branch
	err = wt.PullContext(ctx, &git.PullOptions{RemoteName: "origin",
		ReferenceName:     plumbing.NewBranchReferenceName(r.Repository.GitBranch),
		Auth:              authMethod,
		RecurseSubmodules: git.DefaultSubmoduleRecursionDepth})
	if err != nil && err != git.NoErrAlreadyUpToDate {
		r.Logger.Log("Unable to pull latest changes")
		return err
	}

	return nil
}

func (c GoGitClient) Checkout(r GitRepository, target string) error {
	r.Logger.Log("Checkout repository to " + target)

	rep, err := openRepository(r, GitRepositoryFullPath)
	if err != nil {
		return err
	}

	wt, err := rep.Worktree()

	if err != nil {
		return err
	}

	err = wt.Checkout(&git.CheckoutOptions{
		Hash: plumbing.NewHash(target),
	})

	return err
}

func (c GoGitClient) CanBePulled(r GitRepository) bool {

	rep, err := openRepository(r, GitRepositoryFullPath)
	if err != nil {
		return false
	}

	authMethod, err := c.getAuthMethod(r)
	if err != nil {
		return false
	}

	err = rep.Fetch(&git.FetchOptions{
		Auth: authMethod,
	})

	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return false
	}

	head, err := rep.Head()
	if err != nil {
		return false
	}

	headCommit, err := rep.CommitObject(head.Hash())
	if err != nil {
		return false
	}

	hash, err := rep.ResolveRevision(plumbing.Revision("origin/" + r.Repository.GitBranch))
	if err != nil {
		return false
	}

	lastCommit, err := rep.CommitObject(*hash)
	if err != nil {
		return false
	}

	isAncestor, err := headCommit.IsAncestor(lastCommit)
	return isAncestor && err == nil
}

func (c GoGitClient) GetLastCommitMessage(r GitRepository) (msg string, err error) {
	r.Logger.Log("Get current commit message")

	rep, err := openRepository(r, GitRepositoryFullPath)
	if err != nil {
		return
	}

	headRef, err := rep.Head()
	if err != nil {
		return
	}
	headCommit, err := rep.CommitObject(headRef.Hash())
	if err != nil {
		return
	}

	msg = truncateCommitMessage(headCommit.Message)

	r.Logger.Log("Message: " + msg)

	return
}

func (c GoGitClient) GetLastCommitHash(r GitRepository) (hash string, err error) {
	r.Logger.Log("Get current commit hash")

	rep, err := openRepository(r, GitRepositoryFullPath)
	if err != nil {
		return
	}

	headRef, err := rep.Head()
	if err != nil {
		return
	}
	hash = headRef.Hash().String()
	return
}

func (c GoGitClient) GetLastRemoteCommitHash(r GitRepository) (hash string, err error) {

	rem := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{
		Name: "origin",
		URLs: []string{r.Repository.GitURL},
	})

	auth, err := c.getAuthMethod(r)
	if err != nil {
		return
	}

	refs, err := rem.List(&git.ListOptions{
		Auth: auth,
	})
	if err != nil {
		return
	}

	var lastRemoteRef *plumbing.Reference

	for _, rf := range refs {

		if rf.Name().Short() == r.Repository.GitBranch {
			lastRemoteRef = rf
		}
	}

	if lastRemoteRef != nil {
		hash = lastRemoteRef.Hash().String()
	}

	return
}

func (c GoGitClient) GetRemoteBranches(r GitRepository) ([]string, error) {
	remote := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{
		Name: "origin",
		URLs: []string{r.Repository.GitURL},
	})

	auth, err := c.getAuthMethod(r)

	if err != nil {
		return nil, fmt.Errorf("failed to create SSH auth method: %w", err)
	}

	listOptions := &git.ListOptions{}
	if auth != nil {
		listOptions.Auth = auth
	}

	refs, err := remote.List(listOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to list remote references: %w", err)
	}

	branches := make([]string, 0, len(refs))
	for _, ref := range refs {
		if ref.Name().IsBranch() {
			branches = append(branches, ref.Name().Short())
		}
	}
	return branches, nil
}

func (c GoGitClient) CheckRemoteRef(r GitRepository) (bool, error) {
	auth, err := c.getAuthMethod(r)
	if err != nil {
		var userErr *common_errors.UserVisibleError
		if errors.As(err, &userErr) {
			return false, err
		}
		return false, fmt.Errorf("%w: %w", ErrAccessKeyUnusable, err)
	}

	remote := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{
		Name: "origin",
		URLs: []string{r.Repository.GetGitURL(false)},
	})

	ctx, cancel := r.deadlineContext()
	defer cancel()

	type listResult struct {
		refs []*plumbing.Reference
		err  error
	}
	done := make(chan listResult, 1)

	// The ssh transport of go-git does not watch the context while it connects,
	// so the deadline is enforced here as well.
	go func() {
		refs, listErr := remote.ListContext(ctx, &git.ListOptions{Auth: auth})
		done <- listResult{refs, listErr}
	}()

	var result listResult
	select {
	case result = <-done:
	case <-ctx.Done():
		return false, ctx.Err()
	}

	if errors.Is(result.err, transport.ErrEmptyRemoteRepository) {
		return false, nil
	}
	if result.err != nil {
		return false, result.err
	}

	for _, ref := range result.refs {
		if ref.Name() == plumbing.NewBranchReferenceName(r.Repository.GitBranch) ||
			ref.Name() == plumbing.NewTagReferenceName(r.Repository.GitBranch) {
			return true, nil
		}
	}

	return false, nil
}
