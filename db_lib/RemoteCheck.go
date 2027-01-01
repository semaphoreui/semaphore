package db_lib

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/semaphoreui/semaphore/db"
	"golang.org/x/crypto/ssh/knownhosts"
)

// RemoteStatus is the outcome of a connection test of a git repository. It is a
// fixed set of values, never the text of git: that text can hold credentials.
type RemoteStatus string

const (
	RemoteOK             RemoteStatus = "ok"
	RemoteBranchNotFound RemoteStatus = "branch_not_found"
	RemoteInvalidKey     RemoteStatus = "invalid_key"
	RemoteAuthFailed     RemoteStatus = "auth_failed"
	RemoteHostKeyFailed  RemoteStatus = "host_key_failed"
	RemoteUnreachable    RemoteStatus = "unreachable"
	RemoteTimeout        RemoteStatus = "timeout"
	RemoteFailed         RemoteStatus = "failed"
	// RemoteCanceled is only for the audit log: nobody is left to get the answer.
	RemoteCanceled RemoteStatus = "canceled"
)

// RemoteRefs holds the short names of the branches and tags of a remote, sorted.
type RemoteRefs struct {
	Branches []string
	Tags     []string
}

// newRemoteRefs takes full names, such as refs/heads/main, and ignores the refs
// which are neither a branch nor a tag.
func newRemoteRefs(names []string) RemoteRefs {
	refs := RemoteRefs{Branches: []string{}, Tags: []string{}}
	for _, name := range names {
		if branch, ok := strings.CutPrefix(name, "refs/heads/"); ok {
			refs.Branches = append(refs.Branches, branch)
		} else if tag, ok := strings.CutPrefix(name, "refs/tags/"); ok {
			refs.Tags = append(refs.Tags, tag)
		}
	}
	slices.Sort(refs.Branches)
	slices.Sort(refs.Tags)
	return refs
}

// Has tells whether there is a branch or a tag with this name.
func (r RemoteRefs) Has(name string) bool {
	return slices.Contains(r.Branches, name) || slices.Contains(r.Tags, name)
}

// ErrAccessKeyUnusable marks a key which cannot be handed to git, for example a
// private key with a wrong passphrase.
var ErrAccessKeyUnusable = errors.New("access key can not be used")

type remoteErrorPattern struct {
	status RemoteStatus
	texts  []string
}

// remoteErrorPatterns lists lower-case fragments of the messages of git, ssh,
// curl and go-git. The first match wins: ssh ends every failure with the same
// "could not read from remote repository", after the line which names the cause.
func remoteErrorPatterns() []remoteErrorPattern {
	return []remoteErrorPattern{
		{RemoteHostKeyFailed, []string{
			"host key verification failed",
		}},
		{RemoteAuthFailed, []string{
			"authentication failed",
			"authentication required",
			"authorization failed",
			"invalid auth method",
			// go-git looks for an agent when the repository has no key.
			"ssh agent requested",
			"unable to authenticate",
			"permission denied",
			"access denied",
			"too many authentication failures",
			"could not read username",
			"could not read password",
			"returned error: 401",
			"returned error: 403",
			"repository not found",
			// git daemon
			"no such repository",
			"does not appear to be a git repository",
			"could not be found",
		}},
		{RemoteTimeout, []string{
			"timed out",
			"i/o timeout",
		}},
		{RemoteUnreachable, []string{
			"could not resolve",
			"no such host",
			"connection refused",
			"connection reset",
			"connection closed",
			"no route to host",
			"network is unreachable",
			"failed to connect",
			"couldn't connect",
			"unable to connect",
			"certificate",
			"ssl",
			"tls",
		}},
	}
}

// git quotes the URL: "fatal: repository 'https://host/repo.git/' not found".
var quotedRepositoryNotFound = regexp.MustCompile(`repository '[^']*' not found`)

// quotedOrURL matches what the user chose, a path or an address, which must not
// decide the status.
var quotedOrURL = regexp.MustCompile(`'[^']*'|\w+://\S+`)

// urlInText matches a URL up to the next space. What follows the URL can go with
// it, as a quote or a bracket can also belong to a token.
var urlInText = regexp.MustCompile(`\w+://\S*`)

// errorText returns the message of err with what the command wrote to stderr.
func errorText(err error) string {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		return err.Error() + ": " + strings.TrimSpace(string(exitErr.Stderr))
	}
	return err.Error()
}

// ClassifyRemoteError turns an error of ListRemoteRefs into a status.
func ClassifyRemoteError(err error) RemoteStatus {
	switch {
	case err == nil:
		return RemoteOK
	case errors.Is(err, ErrAccessKeyUnusable):
		return RemoteInvalidKey
	case errors.Is(err, context.DeadlineExceeded):
		return RemoteTimeout
	}

	var hostKeyErr *knownhosts.KeyError
	if errors.As(err, &hostKeyErr) {
		return RemoteHostKeyFailed
	}

	text := strings.ToLower(errorText(err))
	if quotedRepositoryNotFound.MatchString(text) {
		return RemoteAuthFailed
	}

	text = quotedOrURL.ReplaceAllString(text, "")

	for _, pattern := range remoteErrorPatterns() {
		for _, fragment := range pattern.texts {
			if strings.Contains(text, fragment) {
				return pattern.status
			}
		}
	}

	return RemoteFailed
}

// RedactRemoteError returns the text of an error of ListRemoteRefs for the server
// log, without the credentials of the repository.
func RedactRemoteError(err error, repo db.Repository) string {
	text := errorText(err)
	if repo.GitURL != "" {
		text = strings.ReplaceAll(text, repo.GitURL, repo.GetRedactedGitURL())
	}
	// A query with a space in it does not end where a URL in a text does.
	for _, tail := range urlTails(repo.GitURL) {
		text = strings.ReplaceAll(text, tail, "")
	}
	text = urlInText.ReplaceAllStringFunc(text, db.RedactURL)

	password := repo.SSHKey.LoginPassword.Password
	if password == "" {
		return text
	}

	for _, secret := range []string{
		password,
		url.QueryEscape(password),
		url.PathEscape(password),
		url.User(password).String(),
	} {
		text = strings.ReplaceAll(text, secret, "***")
	}

	return text
}

// urlTails returns the query and fragment of a URL, as typed and as encoded when
// the credentials are put into it.
func urlTails(rawURL string) []string {
	spellings := []string{rawURL}
	if parsed, err := url.Parse(rawURL); err == nil {
		spellings = append(spellings, parsed.String())
	}

	var tails []string
	for _, spelling := range spellings {
		if i := strings.IndexAny(spelling, "?#"); i >= 0 {
			tails = append(tails, spelling[i:])
		}
	}
	return tails
}
