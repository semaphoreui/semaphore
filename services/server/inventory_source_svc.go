package server

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/tz"
	proFeatures "github.com/semaphoreui/semaphore/pro/pkg/features"
	proServer "github.com/semaphoreui/semaphore/pro/services/server"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	log "github.com/sirupsen/logrus"
)

type InventorySourceFetcher interface {
	Fetch(ctx context.Context, source db.InventorySource) (db.InventoryDocument, error)
}

// InventorySourceService imports the document of an inventory source in the background
type InventorySourceService struct {
	store        db.Store
	git          InventorySourceFetcher
	secrets      db_lib.SecretDeserializer
	subscription pro_interfaces.SubscriptionService
	now          func() time.Time
	slots        chan struct{}
	checks       chan struct{}
	// timeout is how long a run may take, after it the sync is shown as interrupted and another one may start
	timeout time.Duration
}

// maxInventoryChecksAtOnce is apart from the syncs, a person who repeats a check must not hold them up
const maxInventoryChecksAtOnce = 2

// maxInventorySyncsAtOnce keeps the memory of a server bounded, a parsed inventory may take hundreds of megabytes
const maxInventorySyncsAtOnce = 4

func NewInventorySourceService(
	store db.Store,
	git InventorySourceFetcher,
	secrets db_lib.SecretDeserializer,
	subscription pro_interfaces.SubscriptionService,
) *InventorySourceService {
	return &InventorySourceService{
		store:        store,
		git:          git,
		secrets:      secrets,
		subscription: subscription,
		now:          tz.Now,
		slots:        make(chan struct{}, maxInventorySyncsAtOnce),
		checks:       make(chan struct{}, maxInventoryChecksAtOnce),
		timeout:      db.InventorySourceStaleAfter,
	}
}

func (s *InventorySourceService) Validate(source db.InventorySource) error {
	if err := source.Validate(); err != nil {
		return err
	}

	if source.Type != db.InventorySourceGit {
		if err := proServer.ValidateInventorySource(source); err != nil {
			return err
		}
		return s.checkLicense()
	}

	if source.RepositoryID == nil {
		return common_errors.NewValidationError("source repository must not be empty")
	}

	return nil
}

// checkLicense is asked at every save and sync, a license that ended stops the import and keeps the hosts
func (s *InventorySourceService) checkLicense() error {
	plan, err := proFeatures.CurrentPlan(s.subscription)
	if err != nil {
		return err
	}
	if !proFeatures.GetFeatures(&db.User{}, plan).InventoryExternalSources {
		return db.ErrInventorySourceNoLicense
	}
	return nil
}

// inventoryCheckTimeout is how long a person waits for the answer of a check
const inventoryCheckTimeout = time.Minute

// Check reads the outside system of a source that is not saved yet and counts what a sync would do, it saves nothing
// A check that finds no free place does not wait, the document of a check is as large as of a sync
func (s *InventorySourceService) Check(ctx context.Context, source db.InventorySource) (db.InventorySourceCheck, error) {
	if source.Type == db.InventorySourceGit {
		return db.InventorySourceCheck{}, db.ErrInventorySourceTypeUnsupported
	}

	select {
	case s.checks <- struct{}{}:
	default:
		return db.InventorySourceCheck{Error: "too many checks are running, try again later"}, nil
	}
	defer func() { <-s.checks }()

	ctx, cancel := context.WithTimeout(ctx, inventoryCheckTimeout)
	defer cancel()

	doc, err := proServer.CheckInventorySource(ctx, s.store, s.secrets, source)
	if err != nil {
		return db.InventorySourceCheck{Error: sanitizeSourceError(err.Error())}, nil
	}

	content, err := s.store.GetInventoryContent(source.ProjectID, source.InventoryID)
	if err != nil {
		return db.InventorySourceCheck{}, err
	}
	state := db.InventoryState{Hosts: content.Hosts, Groups: content.Groups, Members: content.Members, Children: map[int][]int{}}
	for _, group := range content.Groups {
		state.Children[group.ID] = group.Children
	}

	plan, err := db.PlanInventorySync(source.ID, state, doc)
	if errors.Is(err, db.ErrInventorySourceEmpty) {
		text := fmt.Sprintf("none of the %d hosts found can be imported, they belong to another source or have an invalid name", len(doc.Hosts))
		return db.InventorySourceCheck{Error: text}, nil
	}
	// The plan fails on what the source brought, a sync would fail the same way
	if err != nil {
		return db.InventorySourceCheck{Error: err.Error()}, nil
	}

	skipped := map[string]bool{}
	for _, skip := range plan.Result.Skipped {
		skipped[skip.Kind+" "+skip.Name] = true
	}

	manual := map[int]bool{}
	for _, host := range content.Hosts {
		manual[host.ID] = host.SourceID == nil
	}

	// The plan counts the adopted groups too, the check warns about the hosts
	check := db.InventorySourceCheck{Removed: plan.Result.HostsRemoved}
	for _, host := range plan.UpdateHosts {
		if manual[host.ID] {
			check.Adopted++
		}
	}
	for _, host := range doc.Hosts {
		if skipped["host "+host.Name] {
			continue
		}
		check.Hosts++
		if len(check.Sample) < 3 {
			check.Sample = append(check.Sample, host.Name)
		}
	}
	for _, group := range doc.Groups {
		if !skipped["group "+group.Name] {
			check.Groups++
		}
	}

	return check, nil
}

// Sync returns false when the source is already syncing, done is called once when the sync ends
func (s *InventorySourceService) Sync(source db.InventorySource, done func(db.InventorySyncResult, error)) (bool, error) {
	now := s.now()
	run, err := s.store.StartInventorySourceSync(source.ProjectID, source.InventoryID, source.ID, now, now.Add(-db.InventorySourceStaleAfter))
	if err != nil || run == 0 {
		return false, err
	}

	go s.run(source, run, done, false)
	return true, nil
}

// SyncScheduled waits for a free slot first, a source taken earlier would spend its time limit in the queue
// It returns false also when the source was synced or its schedule was changed after it was read
func (s *InventorySourceService) SyncScheduled(ctx context.Context, source db.InventorySource, done func(db.InventorySyncResult, error)) (bool, error) {
	// A select with a free slot may take it though the context has ended
	if ctx.Err() != nil {
		return false, nil
	}
	select {
	case s.slots <- struct{}{}:
	case <-ctx.Done():
		return false, nil
	}

	now := s.now()
	run, err := s.store.StartScheduledInventorySourceSync(source, now, now.Add(-db.InventorySourceStaleAfter))
	if err != nil || run == 0 {
		<-s.slots
		return false, err
	}

	go s.run(source, run, done, true)
	return true, nil
}

// Present shows a sync that has run longer than InventorySourceStaleAfter as failed
func (s *InventorySourceService) Present(source db.InventorySource) db.InventorySource {
	if source.Status == db.InventorySourceSyncing && source.SyncStarted != nil &&
		source.SyncStarted.Before(s.now().Add(-db.InventorySourceStaleAfter)) {
		source.Status = db.InventorySourceFailed
		source.LastError = db.InventorySourceInterrupted
	}

	return source
}

func (s *InventorySourceService) run(source db.InventorySource, run int, done func(db.InventorySyncResult, error), hasSlot bool) {
	var result db.InventorySyncResult
	var err error

	defer func() {
		if r := recover(); r != nil {
			log.WithField("source_id", source.ID).Errorf("inventory source sync panicked: %v\n%s", r, debug.Stack())
			result, err = db.InventorySyncResult{}, errors.New("sync failed unexpectedly")
		}

		// A success is stored with the hosts
		if err != nil {
			failErr := s.store.FailInventorySourceSync(source.ProjectID, source.InventoryID, source.ID, run, s.now(), sanitizeSourceError(err.Error()))
			if failErr != nil {
				log.WithError(failErr).WithField("source_id", source.ID).Error("failed to record the inventory source sync")
			}
		}

		if done != nil {
			done(result, err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	if !hasSlot {
		select {
		case s.slots <- struct{}{}:
		case <-ctx.Done():
			err = errors.New("too many syncs are running, try again later")
			return
		}
	}
	defer func() { <-s.slots }()

	// An edit between the request and the start changed the path or the repository, later edits wait for the end
	saved, readErr := s.store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
	if err = readErr; err != nil {
		return
	}
	source = saved

	var doc db.InventoryDocument
	if source.Type == db.InventorySourceGit {
		doc, err = s.git.Fetch(ctx, source)
	} else if err = s.checkLicense(); err == nil {
		doc, err = proServer.FetchInventorySource(ctx, s.store, s.secrets, source)
	}
	if err != nil {
		return
	}

	// The sync is shown as interrupted by now, it must not change the inventory after that
	if ctx.Err() != nil {
		err = errors.New(db.InventorySourceInterrupted)
		return
	}

	result, err = s.store.ApplyInventoryDocument(source.ProjectID, source.InventoryID, source.ID, run, doc)
}
