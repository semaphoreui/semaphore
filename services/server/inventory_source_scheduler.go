package server

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/services/audit"
	log "github.com/sirupsen/logrus"
)

const inventorySourceTickInterval = 60 * time.Second

// InventorySourceScheduler starts a sync of every source whose schedule is on and whose interval has passed
type InventorySourceScheduler struct {
	sources     db.InventorySourceManager
	inventories db.InventoryManager
	service     *InventorySourceService
	recorder    audit.Recorder
	now         func() time.Time

	ctx  context.Context
	stop context.CancelFunc
	wg   sync.WaitGroup
}

func NewInventorySourceScheduler(
	sources db.InventorySourceManager,
	inventories db.InventoryManager,
	service *InventorySourceService,
	recorder audit.Recorder,
) *InventorySourceScheduler {
	ctx, stop := context.WithCancel(context.Background())
	return &InventorySourceScheduler{
		sources:     sources,
		inventories: inventories,
		service:     service,
		recorder:    recorder,
		now:         tz.Now,
		ctx:         ctx,
		stop:        stop,
	}
}

func (s *InventorySourceScheduler) Start() {
	s.wg.Add(1)
	go s.run()
}

func (s *InventorySourceScheduler) Stop() {
	s.stop()
	s.wg.Wait()
}

func (s *InventorySourceScheduler) run() {
	defer s.wg.Done()

	ticker := time.NewTicker(inventorySourceTickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.tick()
		}
	}
}

// tick takes no lock between nodes, the start of a sync lets only one of them in per interval
// It lasts until every due source has got a slot, the ticks that fall into that time are skipped
func (s *InventorySourceScheduler) tick() {
	sources, err := s.sources.GetScheduledInventorySources()
	if err != nil {
		log.WithError(err).Warn("inventory source schedule: failed to list the sources")
		return
	}

	now := s.now()
	actor := audit.WithActor(context.Background(), audit.SystemActor(audit.ComponentScheduler))
	for _, source := range sources {
		if s.ctx.Err() != nil {
			return
		}
		if !inventorySourceDue(source, now) {
			continue
		}

		inventory, err := s.inventories.GetInventory(source.ProjectID, source.InventoryID)
		if err != nil {
			log.WithError(err).WithField("source_id", source.ID).Warn("inventory source schedule: failed to read the inventory")
			continue
		}

		// A source synced or edited after the list was read is not started and gives no error
		_, err = s.service.SyncScheduled(s.ctx, source, func(result db.InventorySyncResult, err error) {
			if err != nil || !result.Changed() {
				return
			}
			s.recorder.Record(actor, audit.NewInventorySourceSyncEvent(inventory, source, result))
		})
		if err != nil {
			log.WithError(err).WithField("source_id", source.ID).Warn("inventory source schedule: failed to start the sync")
		}
	}
}

// inventorySourceDue counts the interval from the end of the last sync of any kind
func inventorySourceDue(source db.InventorySource, now time.Time) bool {
	if source.SyncInterval <= 0 {
		return false
	}
	// The start of a sync waits for the lock of a running one and would then run right after it
	if source.Status == db.InventorySourceSyncing && source.SyncStarted != nil &&
		source.SyncStarted.After(now.Add(-db.InventorySourceStaleAfter)) {
		return false
	}
	if source.Status == db.InventorySourceFailed && strings.HasPrefix(source.LastError, db.InventorySourceSignInRefused) {
		return false
	}
	if source.LastSync == nil {
		return true
	}
	return now.Sub(*source.LastSync) >= time.Duration(source.SyncInterval)*time.Minute
}
