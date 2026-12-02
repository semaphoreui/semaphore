package db_lib

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/pkg/ssh"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"

	log "github.com/sirupsen/logrus"
)

type CmdGitClient struct {
	keyInstaller AccessKeyInstaller
}

func (c CmdGitClient) makeCmd(
	ctx context.Context,
	r GitRepository,
	targetDir GitRepositoryDirType,
	installation ssh.AccessKeyInstallation,
	proxyInstallation ssh.AccessKeyInstallation,
	args ...string,
) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git") //nolint:gosec
	if !r.Deadline.IsZero() {
		// git leaves the transfer to helper processes, which outlive it when only git is killed
		cmd.SysProcAttr = appSysProcAttr()
		cmd.Cancel = func() error { return killCommandTree(cmd) }
		cmd.WaitDelay = 10 * time.Second
	}

	cmd.Env = append(BaseEnvironmentVars(),
		installation.GetGitEnvWithHostConfigs(
			r.HostConfigs, gitProxyOpts(r.Repository, proxyInstallation)...)...)
	cmd.Env = append(cmd.Env, gitProxyEnv(r.Repository)...)

	// Unlike the app runners, git gets HOME only when nothing has set it already,
	// and never gets an empty one: GetHomeDir returns "" for an out-of-range
	// home_dir_mode, and `HOME=` would hide the user's ~/.gitconfig and credential
	// helper, which is the difference between a working and a failing clone. An
	// explicit env_vars: {"HOME": ""} is treated the same way, for the same reason.
	if !hasNonEmptyEnvVar(cmd.Env, "HOME") {
		if homeDir := GetHomeDir(r.Repository, r.TemplateID); homeDir != "" {
			cmd.Env = append(cmd.Env, fmt.Sprintf("HOME=%s", homeDir))
		} else if h := os.Getenv("HOME"); h != "" {
			cmd.Env = append(cmd.Env, fmt.Sprintf("HOME=%s", h))
		}
	}
	appendPlatformEnv(&cmd.Env)

	switch targetDir {
	case GitRepositoryTmpPath:
		cmd.Dir = util.Config.GetProjectTmpDir(r.Repository.ProjectID)
		_, err := os.Stat(cmd.Dir)
		if err != nil {
			if os.IsNotExist(err) {
				err = os.MkdirAll(cmd.Dir, 0755)
				if err != nil {
					log.WithError(err).WithFields(log.Fields{
						"context": "git",
					}).Error("failed to create project temp directory")
				}
			} else {
				log.WithError(err).WithFields(log.Fields{
					"context": "git",
				}).Error("failed to check existing project temp directory")
			}
		}
	case GitRepositoryFullPath:
		cmd.Dir = r.GetFullPath()
	default:
		panic("unknown Repository directory type")
	}

	cmd.Args = append(cmd.Args, args...)

	return cmd
}

// installProxyKey installs the keys of the repository proxy chain into their own
// agent. The proxies are usually reached with different keys than the git server,
// and that agent must not be the git one: ssh stops at the first key the git host
// accepts and would never try the other one.
func (c CmdGitClient) installProxyKey(r GitRepository) (installation ssh.AccessKeyInstallation, err error) {
	proxy := r.Repository.Proxy

	if proxy == nil || proxy.Type != db.ProxySSH {
		return
	}

	keys := ProxyChainKeys(*proxy)
	if len(keys) == 0 {
		return
	}

	return c.keyInstaller.InstallAll(keys, db.AccessKeyRoleGit, r.Logger)
}

func (c CmdGitClient) run(r GitRepository, targetDir GitRepositoryDirType, args ...string) error {
	var err error
	keyInstallation, err := c.keyInstaller.Install(r.Repository.SSHKey, db.AccessKeyRoleGit, r.Logger)

	if err != nil {
		return err
	}

	defer keyInstallation.Destroy() //nolint: errcheck

	proxyKeyInstallation, err := c.installProxyKey(r)
	if err != nil {
		return err
	}

	defer proxyKeyInstallation.Destroy() //nolint: errcheck

	ctx, cancel := r.deadlineContext()
	defer cancel()

	cmd := c.makeCmd(ctx, r, targetDir, keyInstallation, proxyKeyInstallation, args...)

	finishLog := r.Logger.LogCmd(cmd)
	defer finishLog()

	return cmd.Run()
}

func (c CmdGitClient) output(r GitRepository, targetDir GitRepositoryDirType, args ...string) (out string, err error) {
	keyInstallation, err := c.keyInstaller.Install(r.Repository.SSHKey, db.AccessKeyRoleGit, r.Logger)
	if err != nil {
		return
	}

	defer keyInstallation.Destroy() //nolint: errcheck

	proxyKeyInstallation, err := c.installProxyKey(r)
	if err != nil {
		return
	}

	defer proxyKeyInstallation.Destroy() //nolint: errcheck

	ctx, cancel := r.deadlineContext()
	defer cancel()

	bytes, err := c.makeCmd(ctx, r, targetDir, keyInstallation, proxyKeyInstallation, args...).Output()
	if err != nil {
		return
	}
	out = strings.Trim(string(bytes), " \n")
	return
}

func gitSubmoduleJobs() int {
	if util.Config != nil && util.Config.GitSubmoduleJobs >= 1 {
		return util.Config.GitSubmoduleJobs
	}
	return 1
}

// isShallowCheckout reports whether the checkout directory is a shallow clone,
// which git marks with a .git/shallow file.
func isShallowCheckout(r GitRepository) bool {
	_, err := os.Stat(path.Join(r.GetFullPath(), ".git", "shallow"))
	return err == nil
}

func (c CmdGitClient) Clone(r GitRepository) error {
	r.Logger.Log("Cloning Repository " + r.Repository.GetRedactedGitURL())

	var dirName string
	if r.TmpDirName == "" {
		dirName = r.Repository.GetCheckoutDirName(r.TemplateID)
	} else {
		dirName = r.TmpDirName
	}

	targetPath := r.GetFullPath()
	if err := os.MkdirAll(targetPath, 0755); err != nil {
		return err
	}

	args := []string{
		"clone",
		"--recursive",
		"--jobs",
		strconv.Itoa(gitSubmoduleJobs()),
		"--branch",
		r.Repository.GitBranch,
	}

	// Submodules are left at full depth on purpose: --shallow-submodules
	// fetches the recorded submodule commit by hash, which not every git
	// server allows, and a failed submodule fails the whole clone.
	if r.ShallowClone {
		args = append(args, "--depth", "1")
	}

	args = append(args,
		"--end-of-options",
		r.Repository.GetGitURL(true),
		dirName)

	return c.run(r, GitRepositoryTmpPath, args...)
}

func (c CmdGitClient) Pull(r GitRepository) error {
	r.Logger.Log("Updating Repository " + r.Repository.GetRedactedGitURL())

	err := c.run(r, GitRepositoryFullPath, "pull", "origin", "--end-of-options", r.Repository.GitBranch)
	if err != nil {
		return err
	}
	return c.run(r, GitRepositoryFullPath,
		"submodule",
		"update",
		"--init",
		"--recursive",
		"--jobs",
		strconv.Itoa(gitSubmoduleJobs()))
}

func (c CmdGitClient) Checkout(r GitRepository, target string) error {
	r.Logger.Log("Checkout repository to " + target)

	// A shallow checkout holds only the tip of the branch, so a commit a task
	// asks for is usually missing locally. Fetch it by hash first, still at
	// depth 1. The fetch is best effort: the commit may already be local, and
	// when the server refuses a fetch by hash the checkout below reports the
	// missing commit itself. The check is on the checkout, not the flag: an
	// existing shallow clone stays shallow whatever the caller asks for now.
	if isShallowCheckout(r) {
		if err := c.run(r, GitRepositoryFullPath,
			"fetch", "--depth", "1", "origin", "--end-of-options", target); err != nil {
			r.Logger.Log("Fetching commit " + target + " failed, trying to check out the local copy")
		}
	}

	return c.run(r, GitRepositoryFullPath, "checkout", "--end-of-options", target)
}

func (c CmdGitClient) CanBePulled(r GitRepository) bool {
	err := c.run(r, GitRepositoryFullPath, "fetch")
	if err != nil {
		return false
	}

	err = c.run(r, GitRepositoryFullPath,
		"merge-base", "--is-ancestor", "HEAD", "origin/"+r.Repository.GitBranch)

	return err == nil
}

func (c CmdGitClient) GetLastCommitMessage(r GitRepository) (msg string, err error) {
	r.Logger.Log("Get current commit message")

	msg, err = c.output(r, GitRepositoryFullPath, "show-branch", "--no-name", "HEAD")
	if err != nil {
		return
	}

	msg = truncateCommitMessage(msg)

	return
}

func (c CmdGitClient) GetLastCommitHash(r GitRepository) (hash string, err error) {
	r.Logger.Log("Get current commit hash")
	hash, err = c.output(r, GitRepositoryFullPath, "rev-parse", "HEAD")
	return
}

func (c CmdGitClient) GetLastRemoteCommitHash(r GitRepository) (hash string, err error) {
	out, err := c.output(r, GitRepositoryTmpPath, "ls-remote", "--end-of-options", r.Repository.GetGitURL(true), r.Repository.GitBranch)
	if err != nil {
		return
	}

	firstSpaceIndex := strings.IndexAny(out, "\t ")
	if firstSpaceIndex == -1 {
		err = fmt.Errorf("can't retreave remote commit hash")
	}
	if err != nil {
		return
	}

	hash = out[0:firstSpaceIndex]
	return
}

func (c CmdGitClient) GetRemoteBranches(r GitRepository) ([]string, error) {
	out, err := c.output(r, GitRepositoryTmpPath, "ls-remote", "--heads", "--end-of-options", r.Repository.GetGitURL(true))
	if err != nil {
		return nil, err
	}

	if len(out) == 0 {
		return []string{}, nil
	}

	branches := strings.Split(out, "\n")
	branchNames := getRepositoryBranchNames(branches)
	return branchNames, nil
}

func getRepositoryBranchNames(branches []string) []string {
	branchNames := make([]string, 0, len(branches))

	for _, branch := range branches {
		parts := strings.Split(branch, "\t")
		if len(parts) < 2 {
			continue
		}

		refPath := strings.TrimSpace(parts[1])

		const refsHeadsPrefix = "refs/heads/"
		if strings.HasPrefix(refPath, refsHeadsPrefix) {
			branchName := strings.TrimPrefix(refPath, refsHeadsPrefix)
			branchNames = append(branchNames, branchName)
		}
	}

	return branchNames
}

// gitProxyOpts returns the ssh options needed to reach the git server of the
// repository through its proxy chain.
func gitProxyOpts(repo db.Repository, proxyInstallation ssh.AccessKeyInstallation) []string {
	if repo.Proxy == nil {
		return nil
	}

	// An http(s) repository is proxied by git itself, see gitProxyEnv.
	if repo.GetType() == db.RepositoryHTTP {
		return nil
	}

	var socket string
	if proxyInstallation.SSHAgent != nil {
		socket = proxyInstallation.SSHAgent.SocketFile
	}

	return []string{"-o", strconv.Quote(ProxyCommandOption(*repo.Proxy, socket))}
}

// gitProxyEnv returns the environment the proxy of a repository needs. git
// speaks SOCKS and HTTP proxies itself for http(s) remotes, so those are
// configured with the variables it reads rather than with a ProxyCommand.
func gitProxyEnv(repo db.Repository) []string {
	if repo.Proxy == nil || repo.Proxy.Type.IsSSH() {
		return nil
	}

	if repo.GetType() != db.RepositoryHTTP {
		// An ssh remote goes through the connector, which reads its credentials
		// from the environment.
		return ProxyEnv(repo.Proxy)
	}

	proxyURL := ProxyURLWithCredentials(*repo.Proxy)

	return []string{
		"ALL_PROXY=" + proxyURL,
		"HTTP_PROXY=" + proxyURL,
		"HTTPS_PROXY=" + proxyURL,
	}
}
