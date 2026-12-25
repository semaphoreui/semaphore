package runners

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/jwt"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/runners"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

func RunnerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		runnerLog := log.WithFields(log.Fields{
			"context": "runner",
		})
		token := r.Header.Get("X-Runner-Token")

		if token == "" {
			runnerLog.Debug("Runner authentication rejected: no token provided")
			helpers.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid token",
			})
			return
		}

		store := helpers.Store(r)

		runner, err := store.GetRunnerByToken(token)

		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				runnerLog.Debug("Runner authentication rejected: no runner matches token")
			} else {
				runnerLog.WithError(err).Error("Runner authentication lookup failed")
			}
			helpers.WriteJSON(w, http.StatusNotFound, map[string]string{
				"error": "Runner not found",
			})
			return
		}

		if runner.Token != token {
			helpers.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid token",
			})
			return
		}

		r = helpers.SetContextValue(r, "runner", runner)
		r = r.WithContext(audit.WithActor(r.Context(), audit.RunnerActor(runner.ID, runner.Name)))
		next.ServeHTTP(w, r)
	})
}

// maxRunnerTouchInterval caps how stale the stored heartbeat of a polling
// runner may get before GetRunner writes it again.
const maxRunnerTouchInterval = 45 * time.Second

// runnerTouchInterval is how often GetRunner persists the heartbeat of a
// runner that keeps polling. It stays well below the offline timeout, so
// skipping writes in between never makes a live runner look offline.
func runnerTouchInterval() time.Duration {
	interval := min(util.Config.RunnersOfflineTimeout()/3, maxRunnerTouchInterval)
	return interval
}

type RunnerController struct {
	runnerRepo        db.RunnerManager
	taskPool          *tasks.TaskPool
	encryptionService server.AccessKeyEncryptionService
	signer            jwt.Signer
}

func NewRunnerController(runnerRepo db.RunnerManager, taskPool *tasks.TaskPool, encryptionService server.AccessKeyEncryptionService, signer jwt.Signer) *RunnerController {
	return &RunnerController{
		runnerRepo:        runnerRepo,
		taskPool:          taskPool,
		encryptionService: encryptionService,
		signer:            signer,
	}
}

func (c *RunnerController) GetRunner(w http.ResponseWriter, r *http.Request) {
	runner := helpers.GetFromContext(r, "runner").(db.Runner)
	runnerLog := log.WithFields(log.Fields{
		"context":   "runner",
		"runner_id": runner.ID,
	})

	clearCache := false
	startedAtChanged := false
	now := tz.Now()

	// The runner reports its process start time on every poll. It changes on
	// every restart and is persisted next to "touched", so the task reconciler
	// can detect runners that restarted and lost their in-memory job pool.
	if v := r.Header.Get("X-Runner-Started-At"); v != "" {
		if startedAt, parseErr := time.Parse(time.RFC3339, v); parseErr == nil {
			if runner.StartedAt != nil && startedAt.After(*runner.StartedAt) {
				runnerLog.Debug("Runner process restart detected")
			}
			startedAtChanged = runner.StartedAt == nil || !startedAt.Equal(*runner.StartedAt)
			runner.StartedAt = &startedAt
		} else {
			runnerLog.WithError(parseErr).Warn("invalid X-Runner-Started-At header")
		}
	}

	wasOffline := !runner.IsOnline(now, util.Config.RunnersOfflineTimeout())

	if runner.CleaningRequested != nil && (runner.Touched == nil || runner.CleaningRequested.After(*runner.Touched)) {
		clearCache = true
	}

	// A clean request is pending until "touched" passes it, so touch right away
	// to deliver it only once. Otherwise skip the write while the stored
	// heartbeat is fresh enough.
	lastTouch := time.Duration(0)
	if runner.Touched != nil {
		lastTouch = now.Sub(*runner.Touched)
	}

	if wasOffline ||
		startedAtChanged ||
		clearCache ||
		runner.Touched == nil ||
		lastTouch >= runnerTouchInterval() {

		if err := c.runnerRepo.TouchRunner(runner); err != nil {
			runnerLog.WithError(err).Error("runner touch failed")
			helpers.WriteError(w, err)
			return
		}
	}

	if wasOffline {
		runnerLog.Debug("Runner became online")
	}

	data := runners.RunnerState{
		AccessKeys: make(map[int]db.AccessKey),
		ClearCache: clearCache,
	}

	if clearCache {
		data.CacheCleanProjectID = runner.ProjectID
	}

	runningTasks := c.taskPool.GetRunningTasks()

	for _, tsk := range runningTasks {
		if tsk.Task.RunnerID == nil || *tsk.Task.RunnerID != runner.ID {
			continue
		}

		if tsk.Task.Status == task_logger.TaskWaitingStatus || tsk.Task.Status == task_logger.TaskStartingStatus {

			c.prepareRemoteJob(tsk, &runner, &data)

		} else {
			data.CurrentJobs = append(data.CurrentJobs, runners.JobState{
				ID:     tsk.Task.ID,
				Status: tsk.Task.Status,
			})
		}
	}

	helpers.WriteJSON(w, http.StatusOK, data)
}

// prepareRemoteJob builds the job for a waiting/starting task and stages it,
// together with the task's decrypted access keys, into data. On any failure it
// fails and finalizes the task in place, leaving data untouched, so a single
// bad task does not abort the poll for the whole runner.
func (c *RunnerController) prepareRemoteJob(tsk *tasks.TaskRunner, runner *db.Runner, data *runners.RunnerState) {
	// Survey secret variables are stored as a task-bound encrypted
	// access key in the shared DB, so any HA node serving this poll can
	// deliver them. An unreadable (e.g. expired) secret fails the task
	// instead of dispatching it with silently empty variables.
	surveySecrets, err := c.encryptionService.GetTaskSurveySecrets(tsk.Task.ProjectID, tsk.Task.ID)
	if err != nil {
		logger := log.WithError(err).WithFields(log.Fields{
			"runner_id": runner.ID,
			"task_id":   tsk.Task.ID,
			"context":   "survey_secrets",
		})
		if errors.Is(err, server.ErrAccessKeyExpired) {
			logger.Warn("task survey secrets expired before dispatch")
			tsk.Log("Survey secrets expired before the task started. Please run the task again.")
		} else {
			logger.Error("failed to read task survey secrets")
			tsk.Log("Failed to read survey secrets. More details in the server logs.")
		}
		tsk.FailDispatch()
		c.taskPool.FinalizeRemoteTask(tsk, runner)
		return
	}

	jobData := runners.JobData{
		Username:            tsk.Username,
		IncomingVersion:     tsk.IncomingVersion,
		Alias:               tsk.Alias,
		Task:                tsk.Task,
		Template:            tsk.Template,
		Inventory:           tsk.Inventory,
		InventoryRepository: tsk.Inventory.Repository,
		Repository:          tsk.Repository,
		Environment:         tsk.Environment,
		HostConfigs:         tsk.HostConfigs,
	}

	if err = c.taskPool.ApplyRetry(&jobData.Task, &jobData.Template); err != nil {
		tsk.Log("Cannot retry the failed hosts: " + err.Error())
		tsk.FailDispatch()
		c.taskPool.FinalizeRemoteTask(tsk, runner)
		return
	}

	// Always overwrite: the dispatched Secret must be exactly the
	// DB-derived value, never whatever the in-memory task carries
	jobData.Task.Secret = surveySecrets

	if c.signer != nil && tsk.Template.JWTParams != nil && tsk.Template.JWTParams.Enabled {
		ttl, terr := tsk.Template.JWTParams.ParsedTTL()
		if terr != nil {
			log.WithError(terr).WithFields(log.Fields{
				"task_id":     tsk.Task.ID,
				"template_id": tsk.Template.ID,
				"context":     "jwt",
			}).Warn("invalid template jwt_params.ttl")
			tsk.Log("Invalid JWT token lifetime in the template settings: " + terr.Error())
			tsk.FailDispatch()
			c.taskPool.FinalizeRemoteTask(tsk, runner)
			return
		}

		token, jerr := c.signer.Sign(jwt.TaskInfo{
			TaskID:     tsk.Task.ID,
			ProjectID:  tsk.Task.ProjectID,
			TemplateID: tsk.Template.ID,
			UserID:     tsk.Task.UserID,
			Audience:   tsk.Template.JWTParams.Audience,
			TTL:        ttl,
		})
		if jerr != nil {
			log.WithError(jerr).WithFields(log.Fields{
				"task_id": tsk.Task.ID,
				"context": "jwt",
			}).Error("failed to sign task JWT")
			tsk.Log("Failed to sign the task JWT. More details in the server logs.")
			tsk.FailDispatch()
			c.taskPool.FinalizeRemoteTask(tsk, runner)
			return
		}

		jobData.JWT = token
	}

	// The secret of an agent can have become an SSH key or a password since the
	// template was saved. The agent can not use it, so the runner must not get it.
	if key := tsk.Template.HarnessKey; key != nil && key.Type != db.AccessKeyString {
		tsk.Logf("API key of %s, secret %q: access key type not supported for agent API key", tsk.Template.App, key.Name)
		tsk.FailDispatch()
		c.taskPool.FinalizeRemoteTask(tsk, runner)
		return
	}

	// Decrypt all keys of the task before publishing anything, so a
	// task with an undecryptable key fails on its own instead of
	// aborting the poll for the whole runner, and none of its keys
	// leak into the response of a job that is not dispatched.
	taskKeys := make(map[int]db.AccessKey)
	kerr := c.collectTaskAccessKeys(tsk, runner.ID, taskKeys)
	if kerr == nil {
		jobData.AccessKeys, kerr = c.collectMcpTokenKeys(tsk, runner.ID)
	}
	if kerr == nil {
		jobData.AccessKeys, kerr = c.addAgentAPIKey(tsk, runner.ID, jobData.AccessKeys)
	}
	if kerr != nil {
		tsk.Log("Failed to decrypt access keys of the task. More details in the server logs.")
		tsk.FailDispatch()
		c.taskPool.FinalizeRemoteTask(tsk, runner)
		return
	}

	maps.Copy(data.AccessKeys, taskKeys)
	data.NewJobs = append(data.NewJobs, jobData)

	// The job comes from this node's copy of the task, so record what it sends.
	tsk.RecordInventory()
}

// collectTaskAccessKeys decrypts every access key the dispatched task needs
// and stages them into keys, so the caller publishes either all of them or
// none. It returns the first decryption error.
func (c *RunnerController) collectTaskAccessKeys(tsk *tasks.TaskRunner, runnerID int, keys map[int]db.AccessKey) error {
	// The credential of every mapping, so the runner can bind it to its host.
	// Decrypted here rather than reused from loadHostConfigs: a task can wait in
	// the queue long enough for a key to expire between the two.
	for i := range tsk.HostConfigs {
		hostConfig := &tsk.HostConfigs[i]

		if err := c.encryptionService.DeserializeSecret(&hostConfig.SSHKey); err != nil {
			log.WithFields(log.Fields{
				"runner_id":      runnerID,
				"task_id":        tsk.Task.ID,
				"host_config_id": hostConfig.ID,
				"access_key_id":  hostConfig.SSHKeyID,
				"context":        "runner",
			}).WithError(err).Error("Failed to decrypt host config key")
			return err
		}

		keys[hostConfig.SSHKeyID] = hostConfig.SSHKey
	}

	if tsk.Inventory.SSHKeyID != nil {
		if err := c.encryptionService.DeserializeSecret(&tsk.Inventory.SSHKey); err != nil {
			log.WithFields(log.Fields{
				"runner_id":     runnerID,
				"task_id":       tsk.Task.ID,
				"inventory_id":  tsk.Inventory.ID,
				"access_key_id": tsk.Inventory.SSHKey.ID,
				"context":       "runner",
			}).WithError(err).Error("Failed to decrypt inventory key")
			return err
		}
		keys[*tsk.Inventory.SSHKeyID] = tsk.Inventory.SSHKey
	}

	if tsk.Inventory.BecomeKeyID != nil {
		if err := c.encryptionService.DeserializeSecret(&tsk.Inventory.BecomeKey); err != nil {
			log.WithFields(log.Fields{
				"runner_id":     runnerID,
				"task_id":       tsk.Task.ID,
				"inventory_id":  tsk.Inventory.ID,
				"access_key_id": tsk.Inventory.BecomeKey.ID,
				"context":       "runner",
			}).WithError(err).Error("Failed to decrypt become key")
			return err
		}
		keys[*tsk.Inventory.BecomeKeyID] = tsk.Inventory.BecomeKey
	}

	for _, vault := range tsk.Template.Vaults {
		if vault.VaultKeyID == nil {
			continue
		}
		if err := c.encryptionService.DeserializeSecret(vault.Vault); err != nil {
			log.WithFields(log.Fields{
				"runner_id":     runnerID,
				"task_id":       tsk.Task.ID,
				"access_key_id": vault.Vault.ID,
				"context":       "runner",
			}).WithError(err).Error("Failed to decrypt vault")
			return err
		}
		keys[*vault.VaultKeyID] = *vault.Vault
	}

	if tsk.Inventory.RepositoryID != nil {
		if err := c.encryptionService.DeserializeSecret(&tsk.Inventory.Repository.SSHKey); err != nil {
			log.WithFields(log.Fields{
				"runner_id":     runnerID,
				"task_id":       tsk.Task.ID,
				"repository_id": tsk.Inventory.Repository.ID,
				"access_key_id": tsk.Inventory.Repository.SSHKey.ID,
				"context":       "runner",
			}).WithError(err).Error("Failed to decrypt repository key")
			return err
		}
		keys[tsk.Inventory.Repository.SSHKeyID] = tsk.Inventory.Repository.SSHKey
	}

	// Decrypt the task repository key here rather than relying on it having
	// been decrypted earlier (e.g. in TaskRunner.populateDetails). Decryption
	// reads key.Secret (the ciphertext, left intact) and refills the plaintext
	// field, so this is idempotent even if the key is already decrypted.
	if err := c.encryptionService.DeserializeSecret(&tsk.Repository.SSHKey); err != nil {
		log.WithFields(log.Fields{
			"runner_id":     runnerID,
			"task_id":       tsk.Task.ID,
			"repository_id": tsk.Repository.ID,
			"access_key_id": tsk.Repository.SSHKey.ID,
			"context":       "runner",
		}).WithError(err).Error("Failed to decrypt repository key")
		return err
	}
	keys[tsk.Repository.SSHKeyID] = tsk.Repository.SSHKey

	return nil
}

// collectMcpTokenKeys returns the tokens of the task's MCP servers as access
// keys, by key ID. They go into the task's own job and never into the keys the
// jobs of a response share: a token is a snapshot taken with the server's URL
// when the task was loaded (InventoryService), and both can be edited later
// while the key ID stays the same. In a shared map the token of one task would
// replace the token of another and be sent to that task's URL.
//
// The tokens are already decrypted; they never travel in the serialized
// inventory (McpServer.Token is json:"-").
func (c *RunnerController) collectMcpTokenKeys(tsk *tasks.TaskRunner, runnerID int) (map[int]db.AccessKey, error) {
	var keys map[int]db.AccessKey

	for _, server := range tsk.Inventory.McpServers {
		if server.TokenKeyID == nil {
			continue
		}
		if server.Token == "" {
			log.WithFields(log.Fields{
				"runner_id":     runnerID,
				"task_id":       tsk.Task.ID,
				"inventory_id":  tsk.Inventory.ID,
				"access_key_id": *server.TokenKeyID,
				"context":       "runner",
			}).Error("MCP server token is not decrypted")
			return nil, fmt.Errorf("the token of mcp server %s is not decrypted", server.Name)
		}
		if keys == nil {
			keys = make(map[int]db.AccessKey)
		}
		keys[*server.TokenKeyID] = db.AccessKey{
			ID:        *server.TokenKeyID,
			ProjectID: &tsk.Inventory.ProjectID,
			Type:      db.AccessKeyString,
			Owner:     db.AccessKeyShared,
			String:    server.Token,
		}
	}

	return keys, nil
}

// addAgentAPIKey decrypts the LLM API key of an agent task and adds it to the
// task's own keys, which may be nil. Like an MCP token it never goes into the
// keys the jobs of a response share: the secret can be edited between two
// queued tasks, and one of them would then get the version of the other.
func (c *RunnerController) addAgentAPIKey(tsk *tasks.TaskRunner, runnerID int, keys map[int]db.AccessKey) (map[int]db.AccessKey, error) {
	key := tsk.Template.HarnessKey
	if key == nil {
		return keys, nil
	}

	// One secret can be the token of an MCP server too. That value was read
	// together with the URL it is sent to, so it stays.
	if _, ok := keys[key.ID]; ok {
		return keys, nil
	}

	if err := c.encryptionService.DeserializeSecret(key); err != nil {
		log.WithFields(log.Fields{
			"runner_id":     runnerID,
			"task_id":       tsk.Task.ID,
			"template_id":   tsk.Template.ID,
			"access_key_id": key.ID,
			"context":       "runner",
		}).WithError(err).Error("Failed to decrypt the API key of the agent")
		return nil, err
	}

	if keys == nil {
		keys = make(map[int]db.AccessKey)
	}
	keys[key.ID] = db.AccessKey{
		ID:        key.ID,
		Name:      key.Name,
		ProjectID: key.ProjectID,
		Type:      key.Type,
		Owner:     key.Owner,
		String:    key.String,
	}

	return keys, nil
}

func (c *RunnerController) UpdateRunner(w http.ResponseWriter, r *http.Request) {

	runner := helpers.GetFromContext(r, "runner").(db.Runner)
	runnerLog := log.WithFields(log.Fields{
		"context":   "runner",
		"runner_id": runner.ID,
	})

	var body runners.RunnerProgress

	if !helpers.Bind(w, r, &body) {
		runnerLog.Debug("Rejecting runner task update: invalid request body")
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid format",
		})
		return
	}

	taskPool := c.taskPool

	if body.Jobs == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var response runners.RunnerProgressResponse
	logRecordCount := 0

	for _, job := range body.Jobs {
		jobLog := runnerLog.WithField("task_id", job.ID)
		tsk, err := taskPool.GetTask(job.ID)

		if err != nil {
			if errors.Is(err, db.ErrNotFound) {
				// The task no longer exists at all — the runner's job is orphaned.
				jobLog.Debug("Discarding runner task update: task does not exist")
				response.TerminatedJobs = append(response.TerminatedJobs, job.ID)
				continue
			}
			jobLog.WithError(err).Warn("runner progress: task not in local pool and could not be loaded from database")
			continue
		}

		if tsk == nil {
			// Not in the pool. The task may have been stopped and finalized while
			// the runner was offline; check the persisted row so the runner can be
			// told to emergency-stop instead of running the job forever.
			row, rowErr := helpers.Store(r).GetTaskByID(job.ID)
			switch {
			case rowErr != nil && errors.Is(rowErr, db.ErrNotFound):
				// The task no longer exists at all — the runner's job is orphaned.
				jobLog.Debug("Discarding runner task update: task does not exist")
				response.TerminatedJobs = append(response.TerminatedJobs, job.ID)
			case rowErr == nil && row.Status.IsFinished():
				jobLog.WithFields(log.Fields{
					"task_status":     string(row.Status),
					"reported_status": string(job.Status),
				}).Debug("Discarding runner task update: task is already finished")
				response.TerminatedJobs = append(response.TerminatedJobs, job.ID)
			case rowErr != nil:
				jobLog.WithError(rowErr).Warn("runner progress: task not in pool and could not be loaded from database")
			default:
				jobLog.Warn("runner progress: task not found in pool")
			}
			continue
		}

		if tsk.Task.RunnerID == nil || *tsk.Task.RunnerID != runner.ID {
			// The task was reassigned (e.g. reconciler requeued it off an offline
			// runner). Tell this runner to emergency-stop the job instead of
			// rejecting the whole progress batch with 400 — sendProgress treats
			// >=400 as total failure and never applies terminated_jobs, so the
			// old runner would keep executing alongside the new assignee.
			if tsk.Task.RunnerID != nil {
				jobLog = jobLog.WithField("assigned_runner_id", *tsk.Task.RunnerID)
			}
			jobLog.Debug("Discarding stale runner task update: task is no longer assigned to this runner")
			response.TerminatedJobs = append(response.TerminatedJobs, job.ID)
			continue
		}

		if !job.Status.IsValid() {
			jobLog.WithField("reported_status", string(job.Status)).Debug("Rejecting runner task update: invalid status")
			// The status string comes from the runner, so it is not recorded.
			helpers.Audit(r).Record(r.Context(), audit.Event{
				Kind:      audit.RunnerProgressReject,
				Outcome:   audit.OutcomeFailure,
				Reason:    audit.ReasonInvalidStatus,
				Target:    audit.ResourceTarget(audit.TargetTask, job.ID, ""),
				ProjectID: tsk.Task.ProjectID,
			})
			helpers.WriteErrorStatus(w, "Invalid task status", http.StatusBadRequest)
			return
		}

		// The task already reached a terminal status on the server (e.g. force
		// stopped while the runner was offline, or failed by the reconciler).
		// Reject the report — logs included — and tell the runner to
		// emergency-stop the job.
		if tsk.Task.Status.IsFinished() {
			jobLog.WithFields(log.Fields{
				"task_status":     string(tsk.Task.Status),
				"reported_status": string(job.Status),
			}).Debug("Discarding runner task update: task is already finished")
			response.TerminatedJobs = append(response.TerminatedJobs, job.ID)
			continue
		}

		for _, logRecord := range job.LogRecords {
			tsk.LogWithTime(logRecord.Time, logRecord.Message)
		}
		logRecordCount += len(job.LogRecords)

		// The outputs of a workflow task arrive with the success status and
		// must be in the database before it (HA nodes progress the run from
		// the persisted status). A document that fails validation fails the
		// task: the runner is not trusted, and a success without the outputs
		// it reported would be a lie to the downstream nodes.
		if job.Outputs != nil && job.Status == task_logger.TaskSuccessStatus {
			if err = taskPool.StoreRemoteTaskOutputs(tsk, *job.Outputs); err != nil {
				jobLog.WithError(err).Warn("runner reported invalid task outputs")
				tsk.Log("Invalid task outputs reported by the runner: " + err.Error())
				job.Status = task_logger.TaskFailStatus
			}
		}

		// Host stats arrive with any final status and never fail the task.
		if job.Hosts != nil && job.Status.IsFinished() {
			if err = taskPool.StoreTaskHosts(tsk, *job.Hosts); err != nil {
				jobLog.WithError(err).Warn("runner reported invalid host stats")
				tsk.Log("Invalid host stats reported by the runner: " + err.Error())
			}
		}

		tsk.SetStatus(job.Status)

		if job.Commit != nil {
			tsk.SetCommit(job.Commit.Hash, job.Commit.Message)
		}

		// When the runner reports a terminal status, finalize the task here:
		// finish webhook, autorun children, and pool/Redis state cleanup.
		// This is what completes a task independently of the node that
		// originally dispatched it.
		if tsk.Task.Status.IsFinished() {
			runner := runner
			go taskPool.FinalizeRemoteTask(tsk, &runner)
		}
	}

	if len(body.Jobs) > 0 {
		runnerLog.WithFields(log.Fields{
			"reported_jobs":        len(body.Jobs),
			"accepted_log_records": logRecordCount,
			"terminated_jobs":      len(response.TerminatedJobs),
		}).Debug("Runner task update processed")
	}

	helpers.WriteJSON(w, http.StatusOK, response)
}

func RegisterRunner(w http.ResponseWriter, r *http.Request) {
	var register runners.RunnerRegistration

	if !helpers.Bind(w, r, &register) {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid format",
		})
		return
	}

	if register.RegistrationToken == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid registration token",
		})
		return
	}

	store := helpers.Store(r)

	var runner db.Runner
	var err error

	tokenType := audit.RunnerTokenGlobal
	if strings.HasPrefix(register.RegistrationToken, "smrs_") {
		tokenType = audit.RunnerTokenOneTime
		// Otherwise the value is a one-time registration token issued for a specific
		// unregistered runner. The global token cannot be used to register it.
		runner, err = store.RegisterRunner(server.HashRunnerRegistrationToken(register.RegistrationToken), nil)

		if err != nil {
			if errors.Is(err, db.ErrNotFound) || errors.Is(err, db.ErrRunnerAlreadyRegistered) || errors.Is(err, db.ErrRegistrationTokenExpired) {
				helpers.Audit(r).Record(r.Context(), audit.Event{
					Kind:     audit.RunnerLifecycleRegister,
					Outcome:  audit.OutcomeFailure,
					Reason:   audit.ReasonInvalidRegistrationToken,
					Metadata: audit.RunnerRegisterMetadata{Token: tokenType},
				})
			}
			helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "Invalid registration token",
			})
			return
		}
	} else if util.Config.GetRunnerRegistrationToken() != "" && register.RegistrationToken == util.Config.GetRunnerRegistrationToken() {
		// The shared, global registration token creates a brand-new runner.
		runner, err = store.CreateRunner(db.Runner{
			Token:            db.GenerateRunnerToken(),
			Webhook:          register.Webhook,
			Name:             register.Name,
			Tags:             register.Tags,
			MaxParallelTasks: register.MaxParallelTasks,
			Active:           register.Enabled,
			ProjectID:        register.ProjectID,
		})

		if err != nil {
			log.WithError(err).WithFields(log.Fields{
				"context": "runner",
			}).Error("Can't create runner")

			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Unexpected error",
			})
			return
		}
	} else {
		helpers.Audit(r).Record(r.Context(), audit.Event{
			Kind:     audit.RunnerLifecycleRegister,
			Outcome:  audit.OutcomeFailure,
			Reason:   audit.ReasonInvalidRegistrationToken,
			Metadata: audit.RunnerRegisterMetadata{Token: tokenType},
		})
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid registration token",
		})
		return
	}

	log.WithFields(log.Fields{
		"runner_id": runner.ID,
		"context":   "runner",
	}).Info("New runner registered")

	projectID := 0
	if runner.ProjectID != nil {
		projectID = *runner.ProjectID
	}
	helpers.Audit(r).Record(audit.WithActor(r.Context(), audit.RunnerActor(runner.ID, runner.Name)), audit.Event{
		Kind:      audit.RunnerLifecycleRegister,
		Target:    audit.ResourceTarget(audit.TargetRunner, runner.ID, runner.Name),
		ProjectID: projectID,
		Metadata:  audit.RunnerRegisterMetadata{Token: tokenType},
	})

	var res struct {
		Token string `json:"token"`
	}

	res.Token = runner.Token

	helpers.WriteJSON(w, http.StatusOK, res)
}

func UnregisterRunner(w http.ResponseWriter, r *http.Request) {

	runner := helpers.GetFromContext(r, "runner").(db.Runner)

	err := helpers.Store(r).DeleteGlobalRunner(runner.ID)

	// A concurrent unregister already removed the runner.
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Unknown error",
		})
		return
	}

	if err == nil {
		projectID := 0
		if runner.ProjectID != nil {
			projectID = *runner.ProjectID
		}
		helpers.Audit(r).Record(r.Context(), audit.Event{
			Kind:      audit.RunnerLifecycleUnregister,
			Target:    audit.ResourceTarget(audit.TargetRunner, runner.ID, runner.Name),
			ProjectID: projectID,
		})
	}

	w.WriteHeader(http.StatusNoContent)
}
