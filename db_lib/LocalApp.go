package db_lib

import (
	"fmt"
	"os"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/agentprompt"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
)

// GetHomeDir returns the HOME directory value for a task based on the configured
// HomeDirMode. For "project_home" it returns the project tmp directory.
// For "template_dir" and "user_home" it returns the real user HOME (no override).
func GetHomeDir(repo db.Repository, templateID int) string {
	switch util.Config.HomeDirMode {
	case util.HomeDirModeProjectHome:
		return util.Config.GetProjectTmpDir(repo.ProjectID)
	case util.HomeDirModeTemplateDir, util.HomeDirModeUserHome:
		return os.Getenv("HOME")
	default:
		return ""
	}
}

// BaseEnvironmentVars builds the environment for child Git/tool processes.
// Only PATH, Config.ForwardedEnvVars, and Config.EnvVars are forwarded.
// To forward proxy or SSL vars, add them to forwarded_env_vars in the config
// (e.g. ["HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY"])
// or set the SEMAPHORE_FORWARDED_ENV_VARS environment variable.
func BaseEnvironmentVars() []string {
	envMap := make(map[string]string)

	setEnvVar(envMap, "PATH", os.Getenv("PATH"))

	for _, e := range util.Config.ForwardedEnvVars {
		if v := os.Getenv(e); v != "" {
			setEnvVar(envMap, e, v)
		}
	}

	for k, v := range util.Config.EnvVars {
		setEnvVar(envMap, k, v)
	}

	res := make([]string, 0, len(envMap))
	for k, v := range envMap {
		res = append(res, fmt.Sprintf("%s=%s", k, v))
	}

	return res
}

// BaseEnvironmentVar returns the value a child tool process gets for name from
// the base environment (see BaseEnvironmentVars): Config.EnvVars, or the server
// environment when the variable is forwarded. Empty when it is not set there.
func BaseEnvironmentVar(name string) string {
	if v, ok := util.Config.EnvVars[name]; ok {
		return v
	}

	for _, e := range util.Config.ForwardedEnvVars {
		if e == name {
			return os.Getenv(name)
		}
	}

	return ""
}

type LocalAppRunningArgs struct {
	CliArgs         map[string][]string // Stage-specific args (e.g., "init", "apply", "default")
	EnvironmentVars []string
	Inputs          map[string]string
	TaskParams      any
	TemplateParams  any
	// AgentPromptValues are the variables and secrets the prompt of an AI
	// agent can name in ${{ … }}; only an agent app reads them.
	AgentPromptValues agentprompt.Values
	StopCh            <-chan struct{}
}

type LocalAppInstallingArgs struct {
	EnvironmentVars []string
	TplParams       any
	Params          any
	Installer       AccessKeyInstaller
	// GalaxyServer is the only server collections are installed from; nil leaves the choice to ansible.cfg.
	GalaxyServer *GalaxyServer
	// InitArgs are the template and task args of terraform init; other apps ignore them.
	InitArgs []string
	// StopCh is closed when the task is stopped.
	StopCh <-chan struct{}
}

type GalaxyServer struct {
	URL   string
	Token string
	// CACertFile verifies the server in addition to the certificates of the system. May be empty.
	CACertFile string
}

type LocalApp interface {
	SetLogger(logger task_logger.Logger) task_logger.Logger
	InstallRequirements(args LocalAppInstallingArgs) error
	Run(args LocalAppRunningArgs) error
	Clear()
}
