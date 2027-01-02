package db_lib

import (
	"context"
	"errors"
	"maps"
	"net"
	"slices"
	"strconv"

	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/transport"
	gitproto "github.com/go-git/go-git/v5/plumbing/transport/git"
)

// listGitProtoRefs lists the full names of the refs of a git:// repository.
// go-git dials such an address without a context, so a host which drops the
// packets would hold the request for as long as the system keeps trying.
func listGitProtoRefs(ctx context.Context, url string, auth transport.AuthMethod) ([]string, error) {
	refs, err := readGitProtoRefs(ctx, url, auth)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return refs, err
}

func readGitProtoRefs(ctx context.Context, url string, auth transport.AuthMethod) ([]string, error) {
	// The protocol has no authentication.
	if auth != nil {
		return nil, transport.ErrInvalidAuthMethod
	}

	endpoint, err := transport.NewEndpoint(url)
	if err != nil {
		return nil, err
	}

	port := endpoint.Port
	if port <= 0 {
		port = gitproto.DefaultPort
	}
	addr := net.JoinHostPort(endpoint.Host, strconv.Itoa(port))

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close() //nolint:errcheck

	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	request := packp.GitProtoRequest{
		RequestCommand: transport.UploadPackServiceName,
		Pathname:       endpoint.Path,
		Host:           addr,
	}
	if err = request.Encode(conn); err != nil {
		return nil, err
	}

	refs := packp.NewAdvRefs()
	if err = refs.Decode(conn); err != nil {
		if errors.Is(err, packp.ErrEmptyAdvRefs) {
			return nil, nil
		}
		return nil, err
	}

	return slices.Collect(maps.Keys(refs.References)), nil
}
