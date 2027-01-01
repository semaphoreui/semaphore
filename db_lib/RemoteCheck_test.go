package db_lib

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingKeyInstaller struct{}

func (failingKeyInstaller) Install(db.AccessKey, db.AccessKeyRole, task_logger.Logger) (ssh.AccessKeyInstallation, error) {
	return ssh.AccessKeyInstallation{}, errors.New("parsing private key: ssh: no key found")
}

func eachGitClient(t *testing.T, installer AccessKeyInstaller, run func(t *testing.T, client GitClient)) {
	t.Helper()
	t.Run("cmd_git", func(t *testing.T) { run(t, CreateCmdGitClient(installer)) })
	t.Run("go_git", func(t *testing.T) { run(t, CreateGoGitClient(installer)) })
}

func TestCheckRemoteRef_FindsBranchOrTag(t *testing.T) {
	setupGitClientTest(t)
	upstream := t.TempDir()
	gitInit(t, upstream)
	for _, args := range [][]string{
		{"tag", "v1.0"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "tag", "-a", "v2.0", "-m", "annotated"},
		{"branch", "feature/main"},
		// Ends with the full name of another ref.
		{"branch", "refs/heads/nested"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = upstream
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	tests := []struct {
		ref   string
		found bool
	}{
		{"main", true},
		{"feature/main", true},
		{"v1.0", true},
		{"v2.0", true},
		{"missing", false},
		{"nested", false},
		{"feature", false},
	}

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		for _, tt := range tests {
			t.Run(tt.ref, func(t *testing.T) {
				found, err := client.CheckRemoteRef(newTestGitRepo(t, upstream, tt.ref))
				require.NoError(t, err)
				assert.Equal(t, tt.found, found)
			})
		}
	})
}

func TestCheckRemoteRef_EmptyRepository(t *testing.T) {
	setupGitClientTest(t)
	upstream := t.TempDir()
	out, err := exec.Command("git", "init", "-q", "--bare", upstream).CombinedOutput()
	require.NoError(t, err, string(out))

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		found, err := client.CheckRemoteRef(newTestGitRepo(t, upstream, "main"))
		require.NoError(t, err)
		assert.False(t, found)
	})
}

func TestCheckRemoteRef_HTTPFailures(t *testing.T) {
	setupGitClientTest(t)
	const password = "p@ss/w0rd%"

	tests := []struct {
		name     string
		code     int
		expected RemoteStatus
	}{
		{"unauthorized", http.StatusUnauthorized, RemoteAuthFailed},
		{"forbidden", http.StatusForbidden, RemoteAuthFailed},
		{"not found", http.StatusNotFound, RemoteAuthFailed},
		{"server error", http.StatusInternalServerError, RemoteFailed},
	}

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
					w.WriteHeader(tt.code)
				}))
				defer srv.Close()
				repo := newTestGitRepo(t, srv.URL+"/ops.git", "main")
				repo.Repository.SSHKey = db.AccessKey{
					Type:          db.AccessKeyLoginPassword,
					LoginPassword: db.LoginPassword{Login: "bot", Password: password},
				}

				_, err := client.CheckRemoteRef(repo)

				require.Error(t, err)
				assert.Equal(t, tt.expected, ClassifyRemoteError(err), errorText(err))
				text := RedactRemoteError(err, repo.Repository)
				assert.NotContains(t, text, password)
				assert.NotContains(t, text, "w0rd")
			})
		}
	})
}

func TestCheckRemoteRef_Unreachable(t *testing.T) {
	setupGitClientTest(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := l.Addr().String()
	require.NoError(t, l.Close())

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		_, err := client.CheckRemoteRef(newTestGitRepo(t, "http://"+address+"/ops.git", "main"))
		require.Error(t, err)
		assert.Equal(t, RemoteUnreachable, ClassifyRemoteError(err), errorText(err))
	})
}

func TestCheckRemoteRef_StopsAtDeadline(t *testing.T) {
	setupGitClientTest(t)
	// Accepts connections and never answers.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close() //nolint:errcheck

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		repo := newTestGitRepo(t, "http://"+l.Addr().String()+"/ops.git", "main")
		start := time.Now()
		repo.Deadline = start.Add(300 * time.Millisecond)

		_, err := client.CheckRemoteRef(repo)

		require.Error(t, err)
		assert.Equal(t, RemoteTimeout, ClassifyRemoteError(err), errorText(err))
		assert.Less(t, time.Since(start), 5*time.Second)
	})
}

func TestCheckRemoteRef_UnusableKey(t *testing.T) {
	setupGitClientTest(t)
	eachGitClient(t, failingKeyInstaller{}, func(t *testing.T, client GitClient) {
		repo := newTestGitRepo(t, "git@127.0.0.1:ops.git", "main")
		repo.Repository.SSHKey.Type = db.AccessKeySSH

		_, err := client.CheckRemoteRef(repo)

		assert.Equal(t, RemoteInvalidKey, ClassifyRemoteError(err))
	})
}

func TestClassifyRemoteError(t *testing.T) {
	const sshTail = "\nfatal: Could not read from remote repository."
	tests := []struct {
		name     string
		stderr   string
		expected RemoteStatus
	}{
		{"ssh key refused", "git@github.com: Permission denied (publickey)." + sshTail, RemoteAuthFailed},
		{"ssh repository missing", "ERROR: Repository not found." + sshTail, RemoteAuthFailed},
		{"https repository missing", "fatal: repository 'https://h/a.git/' not found", RemoteAuthFailed},
		{"no credentials", "fatal: could not read Username for 'https://h': terminal prompts disabled", RemoteAuthFailed},
		{"host key", "No ED25519 host key is known for h and you have requested strict checking.\nHost key verification failed." + sshTail, RemoteHostKeyFailed},
		{"ssh name", "ssh: Could not resolve hostname h: Name or service not known" + sshTail, RemoteUnreachable},
		{"ssh refused", "ssh: connect to host h port 22: Connection refused" + sshTail, RemoteUnreachable},
		{"ssh timeout", "ssh: connect to host h port 22: Connection timed out" + sshTail, RemoteTimeout},
		{"certificate", "fatal: unable to access 'https://h/': SSL certificate problem: self-signed certificate", RemoteUnreachable},
		{"address does not decide", "fatal: unable to access 'https://h/permission denied.git/': odd", RemoteFailed},
		{"unknown", "fatal: odd", RemoteFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, ClassifyRemoteError(&exec.ExitError{Stderr: []byte(tt.stderr)}))
		})
	}

	assert.Equal(t, RemoteOK, ClassifyRemoteError(nil))
	assert.Equal(t, RemoteTimeout, ClassifyRemoteError(fmt.Errorf("x: %w", context.DeadlineExceeded)))
}

func TestRedactRemoteError_URLCredentials(t *testing.T) {
	err := errors.New("unable to access 'https://bot:a/b@c@git.example.com/ops.git/': odd")

	text := RedactRemoteError(err, db.Repository{})

	assert.Equal(t, "unable to access 'https://git.example.com/ops.git/': odd", text)
}
