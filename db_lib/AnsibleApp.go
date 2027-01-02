package db_lib

import (
	"crypto/md5"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/galaxy"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
)

func getMD5Hash(filepath string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", err
	}
	defer file.Close() //nolint:errcheck

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// hasRequirementsChanges compares the file and the server its content was installed from. The server is ""
// for the usual ones, so hashes of older versions stay valid.
func hasRequirementsChanges(requirementsFilePath, requirementsHashFilePath, server string) bool {
	oldFileMD5HashBytes, err := os.ReadFile(requirementsHashFilePath)
	if err != nil {
		return true
	}

	newFileMD5Hash, err := getMD5Hash(requirementsFilePath)
	if err != nil {
		return true
	}

	return string(oldFileMD5HashBytes) != newFileMD5Hash+server
}

func writeMD5Hash(requirementsFile, requirementsHashFile, server string) error {
	newFileMD5Hash, err := getMD5Hash(requirementsFile)
	if err != nil {
		return err
	}

	return os.WriteFile(requirementsHashFile, []byte(newFileMD5Hash+server), 0o644)
}

type AnsibleApp struct {
	Logger     task_logger.Logger
	Playbook   *AnsiblePlaybook
	Template   db.Template
	Repository db.Repository

	// Set for the duration of InstallRequirements. The key is installed on the
	// first galaxy run rather than up front, see galaxyGitEnvForRun.
	galaxyInstaller AccessKeyInstaller
	galaxyKey       *ssh.AccessKeyInstallation
	builtInGalaxy   bool // collections come from the built-in Galaxy server
}

func (t *AnsibleApp) SetLogger(logger task_logger.Logger) task_logger.Logger {
	t.Logger = logger
	t.Playbook.Logger = logger
	return logger
}

func (t *AnsibleApp) Run(args LocalAppRunningArgs) error {
	// Use "default" key for backward compatibility
	cliArgs := args.CliArgs["default"]
	return t.Playbook.RunPlaybook(cliArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
}

func (t *AnsibleApp) Log(msg string) {
	t.Logger.Log(msg)
}

func (t *AnsibleApp) Clear() {
}

func (t *AnsibleApp) InstallRequirements(args LocalAppInstallingArgs) error {
	if t.skipGalaxyInstall(args) {
		t.Log("Galaxy install step is skipped.\n")
		return nil
	}

	collectionArgs, err := galaxyExtraArgs(args, GalaxyCollection)
	if err != nil {
		return err
	}
	roleArgs, err := galaxyExtraArgs(args, GalaxyRole)
	if err != nil {
		return err
	}

	t.galaxyInstaller = args.Installer
	defer t.destroyGalaxyKey()

	t.builtInGalaxy = args.GalaxyServer != nil
	if t.builtInGalaxy && setsServer(collectionArgs) {
		return errors.New("the collection install arguments have --server, which can not be used together with the Semaphore Galaxy server")
	}

	if t.builtInGalaxy && sentInClear(args.GalaxyServer.URL) {
		t.Log("Warning: the token of the Galaxy server is sent without encryption, use HTTPS for Semaphore.")
	}

	collectionsVars := collectionsEnv(args)
	if t.builtInGalaxy && args.GalaxyServer.CACertFile != "" {
		bundle, bundleErr := caBundle(args.GalaxyServer.CACertFile, collectionsVars, systemCABundles())
		if bundleErr != nil {
			return bundleErr
		}
		defer os.Remove(bundle) //nolint:errcheck
		collectionsVars = append(collectionsVars, "SSL_CERT_FILE="+bundle)
	}

	err = t.installCollectionsRequirements(collectionsVars, collectionArgs)
	if err != nil {
		return err
	}
	return t.installRolesRequirements(args.EnvironmentVars, roleArgs)
}

// collectionsEnv is the environment of `ansible-galaxy collection install`. The built-in Galaxy server is
// the only server of the list: with a second one ansible-galaxy would take the highest version of both, so
// anybody could publish a newer version of an internal collection. A requirement with its own source, such
// as a Git address, still comes from there. Roles keep their own server, the built-in
// one has no roles.
func collectionsEnv(args LocalAppInstallingArgs) []string {
	if args.GalaxyServer == nil {
		return args.EnvironmentVars
	}

	// Last wins over the variables of the task.
	return append(slices.Clone(args.EnvironmentVars),
		"ANSIBLE_GALAXY_SERVER_LIST=semaphore",
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_URL="+args.GalaxyServer.URL,
		"ANSIBLE_GALAXY_SERVER_SEMAPHORE_TOKEN="+args.GalaxyServer.Token,
	)
}

// setsServer finds the argument that would win over the server list.
func setsServer(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		flag, _, _ := strings.Cut(arg, "=")
		return flag == "-s" || flag == "--server"
	})
}

// sentInClear tells whether the token leaves this host over plain HTTP.
func sentInClear(serverURL string) bool {
	u, err := url.Parse(serverURL)
	if err != nil || u.Scheme != "http" {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback())
}

func systemCABundles() []string {
	return []string{
		"/etc/ssl/certs/ca-certificates.crt",                // Debian, Alpine
		"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", // RHEL
		"/etc/pki/tls/certs/ca-bundle.crt",
		"/etc/ssl/ca-bundle.pem", // SUSE
		"/etc/ssl/cert.pem",      // macOS, BSD
	}
}

// caBundle writes a temporary file for SSL_CERT_FILE with the certificate and those trusted so far.
// ansible-galaxy has no option for a certificate, and the variable replaces the certificates of the
// system, which collections from other addresses still need.
func caBundle(certFile string, env, systemBundles []string) (string, error) {
	own, err := os.ReadFile(certFile)
	if err != nil {
		return "", fmt.Errorf("can not read the CA certificate of the server: %w", err)
	}

	trusted := BaseEnvironmentVar("SSL_CERT_FILE")
	for _, v := range env {
		if value, ok := strings.CutPrefix(v, "SSL_CERT_FILE="); ok {
			trusted = value
		}
	}
	if trusted != "" {
		systemBundles = []string{trusted}
	}
	var bundle []byte
	for _, file := range systemBundles {
		if bundle, err = os.ReadFile(file); err == nil {
			break
		}
	}

	file, err := os.CreateTemp("", "semaphore-ca-*.pem")
	if err != nil {
		return "", err
	}
	_, err = file.Write(slices.Concat(bundle, []byte("\n"), own))
	if err = errors.Join(err, file.Close()); err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

// galaxyGitEnvForRun returns the git credentials galaxy's clones need. The
// repository key is installed into an agent here rather than in
// InstallRequirements: most tasks have no requirements file to install, and
// installing up front would decrypt the key and start an agent — one more thing
// that can fail — for every task. The installation is reused across files.
func (t *AnsibleApp) galaxyGitEnvForRun() ([]string, error) {
	env := galaxyGitEnv(t.Repository)

	if t.galaxyInstaller == nil {
		return env, nil
	}

	if t.galaxyKey == nil {
		installation, err := t.galaxyInstaller.Install(t.Repository.SSHKey, db.AccessKeyRoleGit, t.Logger)
		if err != nil {
			return nil, err
		}
		t.galaxyKey = &installation
	}

	return append(env, t.galaxyKey.GetGitEnv()...), nil
}

func (t *AnsibleApp) destroyGalaxyKey() {
	if t.galaxyKey != nil {
		_ = t.galaxyKey.Destroy()
		t.galaxyKey = nil
	}
}

// skipGalaxyInstall reports whether the Galaxy install step must be skipped.
// The template-level flag provides the default; when the template allows
// overriding it, the task-level flag takes precedence.
func (t *AnsibleApp) skipGalaxyInstall(args LocalAppInstallingArgs) bool {
	tplParams, ok := args.TplParams.(*db.AnsibleTemplateParams)
	if !ok || tplParams == nil {
		return false
	}

	skip := tplParams.SkipGalaxyInstall

	if tplParams.AllowOverrideSkipGalaxyInstall {
		if params, ok := args.Params.(*db.AnsibleTaskParams); ok && params != nil {
			skip = params.SkipGalaxyInstall
		}
	}

	return skip
}

func (t *AnsibleApp) getRepoPath() string {
	return t.Repository.GetFullPath(t.Template.ID)
}

// requirementsHashFilePath is the path to the cached hash of a requirements file. Hashes are kept
// under GetInternalPath (repository_<id>_template_<id>_internal) so they are not written next to
// repository files (especially local paths shared by multiple templates). Legacy *.md5 files beside
// requirements.yml are not read.
func (t *AnsibleApp) requirementsHashFilePath(requirementsType GalaxyRequirementsType, requirementsFilePath string) string {
	sum := md5.Sum([]byte(requirementsFilePath))
	internalDir := t.Repository.GetInternalPath(t.Template.ID)
	return path.Join(internalDir, fmt.Sprintf("requirements_%x_%s.md5", sum, requirementsType))
}

func (t *AnsibleApp) installGalaxyRequirementsFile(requirementsType GalaxyRequirementsType, requirementsFilePath string, environmentVars, extraArgs []string) error {
	requirementsHashFilePath := t.requirementsHashFilePath(requirementsType, requirementsFilePath)

	// The other server may have other collections under the same names.
	server := ""
	if requirementsType == GalaxyCollection && t.builtInGalaxy {
		server = " semaphore"
	}

	if _, err := os.Stat(requirementsFilePath); err != nil {
		t.Log("No " + requirementsFilePath + " file found. Skip galaxy install process.\n")
		return nil
	}

	if hasRequirementsChanges(requirementsFilePath, requirementsHashFilePath, server) {
		galaxyArgs := append([]string{
			string(requirementsType),
			"install",
			"-r",
			requirementsFilePath,
			"--force",
		}, extraArgs...)

		if err := t.runGalaxy(galaxyArgs, environmentVars); err != nil {
			return err
		}
		if err := os.MkdirAll(t.Repository.GetInternalPath(t.Template.ID), 0o755); err != nil {
			return err
		}
		if err := writeMD5Hash(requirementsFilePath, requirementsHashFilePath, server); err != nil {
			return err
		}
	} else {
		t.Log(requirementsFilePath + " has no changes. Skip galaxy install process.\n")
	}

	return nil
}

func (t *AnsibleApp) GetPlaybookDir() string {
	playbookPath := path.Join(t.getRepoPath(), t.Template.Playbook)

	return path.Dir(playbookPath)
}

type GalaxyRequirementsType = galaxy.InstallType

const (
	GalaxyRole       = galaxy.InstallRole
	GalaxyCollection = galaxy.InstallCollection
)

func (t *AnsibleApp) installRolesRequirements(environmentVars, extraArgs []string) (err error) {
	// default roles path
	err = t.installGalaxyRequirementsFile(GalaxyRole, path.Join(t.GetPlaybookDir(), "roles", "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}
	err = t.installGalaxyRequirementsFile(GalaxyRole, path.Join(t.GetPlaybookDir(), "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}

	// alternative roles path
	err = t.installGalaxyRequirementsFile(GalaxyRole, path.Join(t.getRepoPath(), "roles", "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}
	err = t.installGalaxyRequirementsFile(GalaxyRole, path.Join(t.getRepoPath(), "requirements.yml"), environmentVars, extraArgs)
	return
}

func (t *AnsibleApp) installCollectionsRequirements(environmentVars, extraArgs []string) (err error) {
	// default collections path
	err = t.installGalaxyRequirementsFile(GalaxyCollection, path.Join(t.GetPlaybookDir(), "collections", "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}
	err = t.installGalaxyRequirementsFile(GalaxyCollection, path.Join(t.GetPlaybookDir(), "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}

	// alternative collections path
	err = t.installGalaxyRequirementsFile(GalaxyCollection, path.Join(t.getRepoPath(), "collections", "requirements.yml"), environmentVars, extraArgs)
	if err != nil {
		return
	}
	err = t.installGalaxyRequirementsFile(GalaxyCollection, path.Join(t.getRepoPath(), "requirements.yml"), environmentVars, extraArgs)
	return
}

func (t *AnsibleApp) runGalaxy(args []string, environmentVars []string) error {
	env, err := t.galaxyEnv(environmentVars)
	if err != nil {
		return err
	}

	return t.Playbook.RunGalaxy(args, env)
}

// galaxyEnv is the environment a galaxy run gets: the git credentials of the
// repository, then what the task supplies.
//
// Task variables come last so a manually configured GIT_* var still wins, except
// for GIT_CONFIG_PARAMETERS, which is merged: it is one variable holding a list
// of rewrites, and the credential mappings of the project put their own in there
// too.
func (t *AnsibleApp) galaxyEnv(environmentVars []string) ([]string, error) {
	gitEnv, err := t.galaxyGitEnvForRun()
	if err != nil {
		return nil, err
	}

	return mergeGitConfigParameters(append(gitEnv, environmentVars...)), nil
}

// mergeGitConfigParameters folds every GIT_CONFIG_PARAMETERS entry into one.
//
// The repository credentials here and the credential mappings of the project
// both produce rewrites, and each sets the variable on its own. Left alone the
// last one wins and the other set is silently dropped, so galaxy loses the
// credential it needs. git resolves several insteadOf rules by longest match,
// so carrying both is safe.
func mergeGitConfigParameters(env []string) []string {
	const key = "GIT_CONFIG_PARAMETERS="

	var params []string

	merged := make([]string, 0, len(env))
	for _, v := range env {
		value, ok := strings.CutPrefix(v, key)
		if !ok {
			merged = append(merged, v)
			continue
		}

		if value != "" {
			params = append(params, value)
		}
	}

	if len(params) > 0 {
		merged = append(merged, key+strings.Join(params, " "))
	}

	return merged
}

// sqQuote quotes s for GIT_CONFIG_PARAMETERS: the value is wrapped in single
// quotes, and any single quote inside it is escaped the way sh requires.
func sqQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// galaxyGitEnv lets ansible-galaxy authenticate to the repository's own git server.
//
// Galaxy shells out to `git clone` for `scm: git` requirements, and those clones
// inherit no credentials, so roles hosted next to the repository fail with
// "could not read Username" (GitHub #3677). Credentials go through
// GIT_CONFIG_PARAMETERS so they stay out of `ps` output and out of the task log,
// which only ever shows the pre-rewrite URL.
func galaxyGitEnv(repo db.Repository) (env []string) {
	// Without this git prompts on /dev/tty and the task hangs instead of failing.
	env = append(env, "GIT_TERMINAL_PROMPT=0")

	if repo.GetType() != db.RepositoryHTTP || repo.SSHKey.Type != db.AccessKeyLoginPassword {
		return
	}

	plain, err := url.Parse(repo.GitURL)
	if err != nil || plain.Host == "" {
		return
	}

	// Scoped to this exact scheme://host[:port] so no other server named in
	// requirements.yml is ever offered the credential.
	plain.Path, plain.RawQuery, plain.Fragment, plain.User = "/", "", "", nil

	withAuth := *plain
	if login := repo.SSHKey.LoginPassword.Login; login == "" {
		withAuth.User = url.User(repo.SSHKey.LoginPassword.Password)
	} else {
		withAuth.User = url.UserPassword(login, repo.SSHKey.LoginPassword.Password)
	}

	// git splits each GIT_CONFIG_PARAMETERS entry at its first "=", and net/url
	// leaves "=" unescaped in userinfo, so a credential containing one would cut
	// the key short and abort the clone with "error: invalid key". git decodes
	// the escape again when it authenticates. Only the credential can hold one:
	// the path, query and fragment are cleared above.
	authURL := strings.ReplaceAll(withAuth.String(), "=", "%3D")

	return append(env, "GIT_CONFIG_PARAMETERS="+sqQuote(
		"url."+authURL+".insteadOf="+plain.String()))
}

// galaxyExtraArgs returns the template-configured arguments for one galaxy
// subcommand. Args are re-validated here because templates can reach the
// database without passing through Template.Validate (backup restore).
func galaxyExtraArgs(args LocalAppInstallingArgs, requirementsType GalaxyRequirementsType) ([]string, error) {
	tplParams, ok := args.TplParams.(*db.AnsibleTemplateParams)
	if !ok || tplParams == nil {
		return nil, nil
	}

	var extra []string
	switch requirementsType {
	case GalaxyRole:
		extra = tplParams.GalaxyRoleArgs
	case GalaxyCollection:
		extra = tplParams.GalaxyCollectionArgs
	}

	if err := galaxy.ValidateInstallArgs(requirementsType, extra); err != nil {
		return nil, err
	}
	return extra, nil
}
