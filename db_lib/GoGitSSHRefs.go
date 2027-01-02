package db_lib

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/transport"
	gitssh "github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"golang.org/x/crypto/ssh"
	"golang.org/x/net/proxy"
)

// maxSSHStderr is how much of the error output of a server is kept.
const maxSSHStderr = 4096

// headBuffer keeps the beginning of what is written to it.
type headBuffer struct {
	buf bytes.Buffer
}

func (b *headBuffer) Write(p []byte) (int, error) {
	if free := maxSSHStderr - b.buf.Len(); free > 0 {
		b.buf.Write(p[:min(free, len(p))])
	}
	return len(p), nil
}

// listSSHRefs lists the full names of the refs of a repository over ssh. go-git can do it too, but
// its ssh transport has no way to stop a handshake, so a server which accepts the
// connection and says nothing would hold the connection forever. Here the
// connection is closed when ctx ends, which fails everything that waits on it.
func listSSHRefs(ctx context.Context, url string, auth transport.AuthMethod) ([]string, error) {
	refs, err := readSSHRefs(ctx, url, auth)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return refs, err
}

func readSSHRefs(ctx context.Context, url string, auth transport.AuthMethod) ([]string, error) {
	endpoint, err := transport.NewEndpoint(url)
	if err != nil {
		return nil, err
	}

	if auth == nil {
		if auth, err = gitssh.DefaultAuthBuilder(endpoint.User); err != nil {
			return nil, err
		}
	}

	sshAuth, ok := auth.(gitssh.AuthMethod)
	if !ok {
		return nil, transport.ErrInvalidAuthMethod
	}

	clientConfig, err := sshAuth.ClientConfig()
	if err != nil {
		return nil, err
	}

	addr := sshAddress(endpoint)

	// Only the keys of an ssh agent get here without a callback. getAuthMethod
	// accepts any host key for a key from the key store, when cloning as well, and
	// the test has to give the result that a task would get.
	if clientConfig.HostKeyCallback == nil {
		knownHosts, err := gitssh.NewKnownHostsDb()
		if err != nil {
			return nil, err
		}
		clientConfig.HostKeyCallback = knownHosts.HostKeyCallback()
		clientConfig.HostKeyAlgorithms = knownHosts.HostKeyAlgorithms(addr)
	}

	// Dials through ALL_PROXY when it is set, as go-git does.
	conn, err := proxy.Dial(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close() //nolint:errcheck

	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	clientConn, channels, requests, err := ssh.NewClientConn(conn, addr, clientConfig)
	if err != nil {
		return nil, err
	}
	client := ssh.NewClient(clientConn, channels, requests)
	defer client.Close() //nolint:errcheck

	session, err := client.NewSession()
	if err != nil {
		return nil, err
	}
	defer session.Close() //nolint:errcheck

	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, err
	}
	// Without it the server would read the end of the input at once.
	if _, err = session.StdinPipe(); err != nil {
		return nil, err
	}
	stderr := &headBuffer{}
	session.Stderr = stderr

	if err = session.Start("git-upload-pack " + quoteSSHPath(endpoint.Path)); err != nil {
		return nil, err
	}

	refs := packp.NewAdvRefs()
	err = refs.Decode(stdout)

	switch {
	case errors.Is(err, packp.ErrEmptyAdvRefs):
		return nil, nil
	case errors.Is(err, packp.ErrEmptyInput):
		// The server has refused, and says why on stderr.
		_ = session.Wait()
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.buf.String()))
	case err != nil:
		return nil, err
	}

	return slices.Collect(maps.Keys(refs.References)), nil
}

// sshAddress applies the ssh config of the server user, as go-git does.
func sshAddress(endpoint *transport.Endpoint) string {
	host, port := endpoint.Host, endpoint.Port
	if port <= 0 {
		port = gitssh.DefaultPort
	}

	if gitssh.DefaultSSHConfig != nil {
		if configHost := gitssh.DefaultSSHConfig.Get(endpoint.Host, "Hostname"); configHost != "" {
			host = configHost
			if configPort, err := strconv.Atoi(gitssh.DefaultSSHConfig.Get(endpoint.Host, "Port")); err == nil {
				port = configPort
			}
		}
	}

	return net.JoinHostPort(host, strconv.Itoa(port))
}

// quoteSSHPath quotes a path for the shell of the server the way git does.
func quoteSSHPath(path string) string {
	return "'" + strings.NewReplacer("'", `'\''`, "!", `'\!'`).Replace(path) + "'"
}
