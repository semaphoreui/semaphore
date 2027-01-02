package db

import (
	"encoding/base64"
	"slices"
	"time"

	"github.com/gorilla/securecookie"
)

type RunnerState string

// RunnerStatus reports whether a runner is currently reachable.
type RunnerStatus string

const (
	RunnerStatusOnline  RunnerStatus = "online"
	RunnerStatusOffline RunnerStatus = "offline"
)

type RunnerTagFilterMode string

const (
	RunnerFilterTagCompleteMatch RunnerTagFilterMode = "complete_match"
	RunnerFilterHasAnyTag        RunnerTagFilterMode = "has_any_tag"
	RunnerFilterIgnoreTags       RunnerTagFilterMode = "ignore_tags"
	RunnerFilterIsDefault        RunnerTagFilterMode = "is_default"
)

type Runner struct {
	ID                int        `db:"id" json:"id"`
	Token             string     `db:"token" json:"-" backup:"-"`
	ProjectID         *int       `db:"project_id" json:"project_id"`
	Webhook           string     `db:"webhook" json:"webhook"`
	MaxParallelTasks  int        `db:"max_parallel_tasks" json:"max_parallel_tasks"`
	Active            bool       `db:"active" json:"active"`
	IsDefault         bool       `db:"is_default" json:"is_default"`
	Name              string     `db:"name" json:"name"`
	Tags              []string   `db:"-" json:"tags" backup:"tags"`
	Touched           *time.Time `db:"touched" json:"touched"`
	CleaningRequested *time.Time `db:"cleaning_requested" json:"cleaning_requested"`

	// StartedAt is the runner process's start time, reported by the runner on
	// every poll (X-Runner-Started-At header) and persisted next to Touched.
	// It changes on every restart, which is how the server detects that a
	// runner lost its in-memory job pool while still polling.
	StartedAt *time.Time `db:"started_at" json:"started_at"`

	// Executor is where the runner runs its tasks, as it reports on every poll
	// (X-Runner-Executor header). Nil until the first poll, and for a runner
	// older than the header.
	Executor *string `db:"executor" json:"executor" backup:"-"`

	PublicKey *string `db:"public_key" json:"-"`

	// Registered is a transient flag (never persisted) used at creation time to
	// request a runner without an auth token. Such a runner gets a one-time,
	// short-lived registration token instead and must be registered later by
	// presenting that token to `semaphore runner register`.
	Registered bool `db:"-" json:"registered"`

	// Status is a transient field (never persisted) reporting whether the runner
	// is currently online or offline, derived from heartbeat liveness. It is
	// populated for API responses via FillStatus.
	Status RunnerStatus `db:"-" json:"status"`

	// RegistrationTokenHash is the stored SHA-256 hash of the one-time registration
	// token (the plaintext is never persisted). It is issued on demand via
	// RegenerateRegistrationToken, not at creation time.
	RegistrationTokenHash      *string    `db:"registration_token" json:"-" backup:"-"`
	RegistrationTokenExpiresAt *time.Time `db:"registration_token_expires_at" json:"-" backup:"-"`
}

// RunsContainers reports whether the runner runs its tasks in containers, so that an execution
// environment can be given to it. The names are those of util.ExecutorType.
func (r Runner) RunsContainers() bool {
	return r.Executor != nil && (*r.Executor == "docker" || *r.Executor == "k8s")
}

// MayRunContainers also counts a webhook runner that has not reported its executor: it polls only
// when it is called, so one that was used before the upgrade would otherwise never be called again.
// The delivery of the task checks it once more.
func (r Runner) MayRunContainers() bool {
	return r.RunsContainers() || r.Webhook != "" && r.Executor == nil
}

// IsRegistered reports whether the runner has been registered (has a token).
func (r Runner) IsRegistered() bool {
	return r.Token != ""
}

// GenerateRunnerToken creates a new runner authentication token.
func GenerateRunnerToken() string {
	return base64.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(32))
}

// HasTag reports whether the runner is tagged with the given tag.
func (r Runner) HasTag(tag string) bool {
	return slices.Contains(r.Tags, tag)
}

// IsOnline reports whether the runner is considered reachable for dispatch.
// A poll-based runner is online while its last poll (Touched) is within
// offlineTimeout. Webhook-driven runners do not poll, so heartbeat staleness
// does not apply to them — they are always dispatch candidates.
func (r Runner) IsOnline(now time.Time, offlineTimeout time.Duration) bool {
	if r.Webhook != "" {
		return true
	}
	return r.Touched != nil && now.Sub(*r.Touched) <= offlineTimeout
}

// HasFreeCapacity reports whether the runner can take one more task.
// MaxParallelTasks == 0 means unlimited.
func (r Runner) HasFreeCapacity(runningTasks int) bool {
	return r.MaxParallelTasks == 0 || runningTasks < r.MaxParallelTasks
}

// FillStatus populates the transient Status field from heartbeat liveness.
func (r *Runner) FillStatus(now time.Time, offlineTimeout time.Duration) {
	if r.IsOnline(now, offlineTimeout) {
		r.Status = RunnerStatusOnline
	} else {
		r.Status = RunnerStatusOffline
	}
}

type RunnerTag struct {
	Tag             string `db:"-" json:"tag"`
	NumberOfRunners int    `db:"-" json:"number_of_runners"`
}
