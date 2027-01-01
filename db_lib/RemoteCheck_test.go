package db_lib

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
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

func TestListRemoteRefs_BranchesAndTags(t *testing.T) {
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

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		refs, err := client.ListRemoteRefs(newTestGitRepo(t, upstream, "main"))
		require.NoError(t, err)
		assert.Equal(t, []string{"feature/main", "main", "refs/heads/nested"}, refs.Branches)
		assert.Equal(t, []string{"v1.0", "v2.0"}, refs.Tags)
	})
}

func TestRemoteRefs_Has(t *testing.T) {
	refs := newRemoteRefs([]string{"HEAD", "refs/heads/feature/main", "refs/tags/v1.0", "refs/pull/1/head", ""})
	assert.True(t, refs.Has("feature/main"))
	assert.True(t, refs.Has("v1.0"))
	for _, name := range []string{"main", "feature", "HEAD", "1/head", ""} {
		assert.False(t, refs.Has(name), name)
	}
}

func TestListRemoteRefs_EmptyRepository(t *testing.T) {
	setupGitClientTest(t)
	upstream := t.TempDir()
	out, err := exec.Command("git", "init", "-q", "--bare", upstream).CombinedOutput()
	require.NoError(t, err, string(out))

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		refs, err := client.ListRemoteRefs(newTestGitRepo(t, upstream, "main"))
		require.NoError(t, err)
		assert.Equal(t, RemoteRefs{Branches: []string{}, Tags: []string{}}, refs)
	})
}

func TestListRemoteRefs_HTTPFailures(t *testing.T) {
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

				_, err := client.ListRemoteRefs(repo)

				require.Error(t, err)
				assert.Equal(t, tt.expected, ClassifyRemoteError(err), errorText(err))
				text := RedactRemoteError(err, repo.Repository)
				assert.NotContains(t, text, password)
				assert.NotContains(t, text, "w0rd")
			})
		}
	})
}

func TestListRemoteRefs_Unreachable(t *testing.T) {
	setupGitClientTest(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := l.Addr().String()
	require.NoError(t, l.Close())

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		_, err := client.ListRemoteRefs(newTestGitRepo(t, "http://"+address+"/ops.git", "main"))
		require.Error(t, err)
		assert.Equal(t, RemoteUnreachable, ClassifyRemoteError(err), errorText(err))
	})
}

// The server accepts the connection and never answers. It must see the connection
// closed: an answer in time is not enough when the connection outlives it.
func TestListRemoteRefs_DeadlineClosesConnection(t *testing.T) {
	setupGitClientTest(t)
	key := newSSHTestKey(t)

	for _, scheme := range []string{"http", "ssh", "git"} {
		t.Run(scheme, func(t *testing.T) {
			eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
				if _, isCmd := client.(CmdGitClient); isCmd && scheme == "ssh" {
					if _, err := exec.LookPath("ssh"); err != nil {
						t.Skip("no ssh program")
					}
				}
				l, err := net.Listen("tcp", "127.0.0.1:0")
				require.NoError(t, err)
				defer l.Close() //nolint:errcheck
				closed := make(chan struct{})
				go func() {
					conn, err := l.Accept()
					if err != nil {
						return
					}
					defer conn.Close() //nolint:errcheck
					_, _ = io.Copy(io.Discard, conn)
					close(closed)
				}()

				repo := newTestGitRepo(t, scheme+"://"+l.Addr().String()+"/ops.git", "main")
				if scheme == "ssh" {
					repo.Repository.SSHKey = key
				}
				start := time.Now()
				repo.Deadline = start.Add(500 * time.Millisecond)

				_, err = client.ListRemoteRefs(repo)

				require.Error(t, err)
				assert.Equal(t, RemoteTimeout, ClassifyRemoteError(err), errorText(err))
				assert.Less(t, time.Since(start), 5*time.Second)
				select {
				case <-closed:
				case <-time.After(5 * time.Second):
					assert.Fail(t, "the connection outlives the deadline")
				}
			})
		})
	}
}

// A request which was cancelled must not leave git running.
func TestListRemoteRefs_ContextStops(t *testing.T) {
	setupGitClientTest(t)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()

	eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(300*time.Millisecond, cancel)
		repo := newTestGitRepo(t, srv.URL+"/ops.git", "main")
		repo.Context = ctx
		repo.Deadline = time.Now().Add(20 * time.Second)

		_, err := client.ListRemoteRefs(repo)

		assert.ErrorIs(t, err, context.Canceled)
	})
}

func newSSHTestKey(t *testing.T) db.AccessKey {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	block, err := gossh.MarshalPrivateKey(private, "")
	require.NoError(t, err)
	return db.AccessKey{Type: db.AccessKeySSH, SshKey: db.SshKey{Login: "git", PrivateKey: string(pem.EncodeToMemory(block))}}
}

// newSSHGitServer serves the repositories of a directory to one key.
func newSSHGitServer(t *testing.T, root string, allowed db.AccessKey) string {
	t.Helper()
	allowedSigner, err := gossh.ParsePrivateKey([]byte(allowed.SshKey.PrivateKey))
	require.NoError(t, err)
	hostSigner, err := gossh.ParsePrivateKey([]byte(newSSHTestKey(t).SshKey.PrivateKey))
	require.NoError(t, err)
	serverConfig := &gossh.ServerConfig{
		PublicKeyCallback: func(_ gossh.ConnMetadata, key gossh.PublicKey) (*gossh.Permissions, error) {
			if string(key.Marshal()) != string(allowedSigner.PublicKey().Marshal()) {
				return nil, errors.New("unknown key")
			}
			return nil, nil
		},
	}
	serverConfig.AddHostKey(hostSigner)

	serve := func(conn net.Conn) {
		defer conn.Close() //nolint:errcheck
		_, channels, requests, err := gossh.NewServerConn(conn, serverConfig)
		if err != nil {
			return
		}
		go gossh.DiscardRequests(requests)
		for newChannel := range channels {
			channel, channelRequests, err := newChannel.Accept()
			if err != nil {
				return
			}
			for request := range channelRequests {
				if request.Type != "exec" {
					_ = request.Reply(false, nil)
					continue
				}
				_ = request.Reply(true, nil)
				var payload struct{ Command string }
				_ = gossh.Unmarshal(request.Payload, &payload)
				cmd := exec.Command("sh", "-c", strings.Replace(payload.Command, "'/", "'"+root+"/", 1))
				cmd.Stdout, cmd.Stderr = channel, channel.Stderr()
				stdin, _ := cmd.StdinPipe()
				go func() { _, _ = io.Copy(stdin, channel); _ = stdin.Close() }()
				status := uint32(0)
				if cmd.Run() != nil {
					status = 128
				}
				_, _ = channel.SendRequest("exit-status", false, gossh.Marshal(struct{ Status uint32 }{status}))
				_ = channel.Close()
				break
			}
		}
	}

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()
	return "ssh://git@" + l.Addr().String()
}

func TestGoGitClient_ListRemoteRefs_SSH(t *testing.T) {
	setupGitClientTest(t)
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "ops"), 0755))
	gitInit(t, filepath.Join(root, "ops"))
	out, err := exec.Command("git", "-C", filepath.Join(root, "ops"), "tag", "v1.0").CombinedOutput()
	require.NoError(t, err, string(out))
	out, err = exec.Command("git", "init", "-q", "--bare", filepath.Join(root, "empty")).CombinedOutput()
	require.NoError(t, err, string(out))

	key := newSSHTestKey(t)
	server := newSSHGitServer(t, root, key)

	tests := []struct {
		name     string
		path     string
		ref      string
		key      db.AccessKey
		found    bool
		expected RemoteStatus
	}{
		{"branch", "/ops", "main", key, true, RemoteOK},
		{"tag", "/ops", "v1.0", key, true, RemoteOK},
		{"missing branch", "/ops", "dev", key, false, RemoteOK},
		{"empty repository", "/empty", "main", key, false, RemoteOK},
		{"missing repository", "/none", "main", key, false, RemoteAuthFailed},
		{"other key", "/ops", "main", newSSHTestKey(t), false, RemoteAuthFailed},
		{"password key", "/ops", "main", db.AccessKey{Type: db.AccessKeyLoginPassword}, false, RemoteAuthFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTestGitRepo(t, server+tt.path, tt.ref)
			repo.Repository.SSHKey = tt.key
			repo.Deadline = time.Now().Add(10 * time.Second)

			refs, err := CreateGoGitClient(nopKeyInstaller{}).ListRemoteRefs(repo)

			assert.Equal(t, tt.expected, ClassifyRemoteError(err), "%v", err)
			assert.Equal(t, tt.found, refs.Has(tt.ref))
		})
	}
}

// newGitDaemon serves the repositories of a directory over git://.
func newGitDaemon(t *testing.T, root string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close() //nolint:errcheck
				cmd := exec.Command("git", "daemon", "--inetd", "--export-all", "--informative-errors", "--base-path="+root)
				stdin, _ := cmd.StdinPipe()
				go func() { _, _ = io.Copy(stdin, conn); _ = stdin.Close() }()
				cmd.Stdout = conn
				_ = cmd.Run()
			}()
		}
	}()
	return "git://" + l.Addr().String()
}

func TestListRemoteRefs_GitProtocol(t *testing.T) {
	setupGitClientTest(t)
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "ops"), 0755))
	gitInit(t, filepath.Join(root, "ops"))
	out, err := exec.Command("git", "init", "-q", "--bare", filepath.Join(root, "empty")).CombinedOutput()
	require.NoError(t, err, string(out))
	server := newGitDaemon(t, root)

	tests := []struct {
		path     string
		found    bool
		expected RemoteStatus
	}{
		{"/ops", true, RemoteOK},
		{"/empty", false, RemoteOK},
		{"/none", false, RemoteAuthFailed},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			eachGitClient(t, nopKeyInstaller{}, func(t *testing.T, client GitClient) {
				repo := newTestGitRepo(t, server+tt.path, "main")
				repo.Deadline = time.Now().Add(10 * time.Second)

				refs, err := client.ListRemoteRefs(repo)

				assert.Equal(t, tt.expected, ClassifyRemoteError(err), "%v", err)
				assert.Equal(t, tt.found, refs.Has("main"))
			})
		})
	}
}

func TestQuoteSSHPath(t *testing.T) {
	assert.Equal(t, `'/a'\''; id '\!'b'`, quoteSSHPath("/a'; id !b"))
}

func TestListRemoteRefs_UnusableKey(t *testing.T) {
	setupGitClientTest(t)
	eachGitClient(t, failingKeyInstaller{}, func(t *testing.T, client GitClient) {
		repo := newTestGitRepo(t, "git@127.0.0.1:ops.git", "main")
		repo.Repository.SSHKey.Type = db.AccessKeySSH

		_, err := client.ListRemoteRefs(repo)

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
	assert.Equal(t, RemoteHostKeyFailed, ClassifyRemoteError(
		fmt.Errorf("ssh: handshake failed: %w", &knownhosts.KeyError{})), "unknown host key")
	assert.Equal(t, RemoteHostKeyFailed, ClassifyRemoteError(
		fmt.Errorf("ssh: handshake failed: %w", &knownhosts.KeyError{Want: []knownhosts.KnownKey{{}}})), "changed host key")
	assert.Equal(t, RemoteTimeout, ClassifyRemoteError(fmt.Errorf("x: %w", context.DeadlineExceeded)))
}

func TestRedactRemoteError_URLCredentials(t *testing.T) {
	err := errors.New("unable to access 'https://bot:a/b@c@git.example.com/ops.git/': odd")

	text := RedactRemoteError(err, db.Repository{})

	assert.Equal(t, "unable to access 'https://git.example.com/ops.git/': odd", text)
}

func TestRedactRemoteError_AmbiguousTokens(t *testing.T) {
	tests := []struct {
		name string
		url  string
		text string
	}{
		{"at sign in query", "", "fatal: unable to access 'https://h/ops.git?token=secret1@secret2/': odd"},
		{"at sign in fragment", "", "fatal: 'https://h/ops.git#secret1@secret2' odd"},
		{"apostrophe in query", "", "fatal: 'https://h/ops.git?token=secret1'secret2' odd"},
		{"space in query, other path encoding", "https://h/o{p}s.git?token=secret1 secret2",
			"fatal: 'https://bot:pw@h/o%7Bp%7Ds.git?token=secret1 secret2' odd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := RedactRemoteError(errors.New(tt.text), db.Repository{GitURL: tt.url})

			assert.NotContains(t, text, "secret")
			assert.NotContains(t, text, "pw")
			assert.Contains(t, text, "fatal: ")
		})
	}
}

func TestRedactRemoteError_URLQuery(t *testing.T) {
	for _, raw := range []string{
		"https://h/ops.git?access_token=typed-secret",
		"https://h/ops.git#typed-secret",
		"https://h/ops.git?t=a b'typed-secret",
	} {
		for _, format := range []string{"unable to access '%s/': odd", `Get "%s/info/refs?service=git-upload-pack": EOF`} {
			text := RedactRemoteError(fmt.Errorf(format, raw), db.Repository{GitURL: raw})
			assert.NotContains(t, text, "typed-secret")
			assert.Contains(t, text, "https://h/ops.git")
		}
	}
}
