package server

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/audit/audittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInventorySourceDue(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time { at := now.Add(-d); return &at }
	tests := []struct {
		name   string
		source db.InventorySource
		due    bool
	}{
		{"never synced", db.InventorySource{SyncInterval: 10}, true},
		{"interval passed", db.InventorySource{SyncInterval: 10, LastSync: ago(10 * time.Minute)}, true},
		{"interval not passed", db.InventorySource{SyncInterval: 10, LastSync: ago(9*time.Minute + 59*time.Second)}, false},
		{"no interval", db.InventorySource{}, false},
		{"syncing", db.InventorySource{SyncInterval: 10, LastSync: ago(time.Hour), Status: db.InventorySourceSyncing, SyncStarted: ago(29 * time.Minute)}, false},
		{"sign-in refused", db.InventorySource{SyncInterval: 10, LastSync: ago(time.Hour), Status: db.InventorySourceFailed, LastError: db.InventorySourceSignInRefused + ", wrong password"}, false},
		{"stale sync", db.InventorySource{SyncInterval: 10, LastSync: ago(time.Hour), Status: db.InventorySourceSyncing, SyncStarted: ago(31 * time.Minute)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.due, inventorySourceDue(tt.source, now))
		})
	}
}

// createScheduledInventorySource returns a source that syncs every 10 minutes
func createScheduledInventorySource(t *testing.T) (*sql.SqlDb, db.InventorySource) {
	t.Helper()
	store, source := createTestInventorySource(t)
	source.SyncEnabled, source.SyncInterval = true, 10
	require.NoError(t, store.UpdateInventorySource(source))
	return store, source
}

func waitForSourceSync(t *testing.T, store *sql.SqlDb, source db.InventorySource) db.InventorySource {
	t.Helper()
	var got db.InventorySource
	require.Eventually(t, func() bool {
		var err error
		got, err = store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
		return err == nil && got.Status != "" && got.Status != db.InventorySourceSyncing
	}, 5*time.Second, 5*time.Millisecond)
	return got
}

func TestInventorySourceScheduler_SyncsADueSource(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	fetcher := &fakeInventoryFetcher{doc: db.InventoryDocument{Hosts: []db.InventoryDocumentHost{{Name: "web-01"}}}}
	rec := &audittest.Recorder{}
	scheduler := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), rec)

	scheduler.tick()

	got := waitForSourceSync(t, store, source)
	assert.Equal(t, db.InventorySourceSuccess, got.Status)
	require.Eventually(t, func() bool { return len(rec.All()) == 1 }, 5*time.Second, 5*time.Millisecond)
	recorded := rec.All()[0]
	assert.Equal(t, audit.SystemActor(audit.ComponentScheduler), recorded.Actor)
	assert.Equal(t, audit.ResourceInventorySourceSync, recorded.Event.Kind)
	assert.Equal(t, audit.ResourceTarget(audit.TargetInventorySource, source.ID, "git"), recorded.Event.Target)
	assert.Equal(t, audit.InventorySourceSyncMetadata{InventoryID: source.InventoryID, InventoryName: "managed", HostsAdded: 1}, recorded.Event.Metadata)

	// The interval has not passed
	scheduler.tick()
	assert.EqualValues(t, 1, fetcher.entered.Load())

	// A sync without changes is not recorded
	scheduler.now = func() time.Time { return got.LastSync.Add(10 * time.Minute) }
	scheduler.tick()
	require.Eventually(t, func() bool { return fetcher.entered.Load() == 2 }, 5*time.Second, 5*time.Millisecond)
	waitForSourceSync(t, store, source)
	assert.Len(t, rec.All(), 1)
}

func TestInventorySourceScheduler_SkipsARunningSource(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	second, err := store.CreateInventorySource(db.InventorySource{
		ProjectID: source.ProjectID, InventoryID: source.InventoryID, Name: "edge", Type: db.InventorySourceGit,
		Params: db.MapStringAnyField{"path": "edge.yml"}, SyncEnabled: true, SyncInterval: 10,
	})
	require.NoError(t, err)
	fetcher := &fakeInventoryFetcher{doc: db.InventoryDocument{Hosts: []db.InventoryDocumentHost{{Name: "web-01"}}}, release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(fetcher.release) })
	t.Cleanup(release)
	scheduler := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), &audittest.Recorder{})

	scheduler.tick()
	require.Eventually(t, func() bool { return fetcher.entered.Load() == 2 }, 5*time.Second, 5*time.Millisecond)
	scheduler.tick()

	assert.EqualValues(t, 2, fetcher.entered.Load())
	release()
	waitForSourceSync(t, store, source)
	waitForSourceSync(t, store, second)
}

func TestInventorySourceScheduler_TwoNodesSyncOnce(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	fetcher := &fakeInventoryFetcher{doc: db.InventoryDocument{Hosts: []db.InventoryDocumentHost{{Name: "web-01"}}}, release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(fetcher.release) })
	t.Cleanup(release)
	one := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), &audittest.Recorder{})
	two := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), &audittest.Recorder{})

	one.tick()
	two.tick()

	require.Eventually(t, func() bool { return fetcher.entered.Load() == 1 }, 5*time.Second, 5*time.Millisecond)
	release()
	waitForSourceSync(t, store, source)
	assert.EqualValues(t, 1, fetcher.entered.Load())
}

func TestInventorySourceService_ScheduledSyncRefusesASourceSyncedAfterItWasRead(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	fetcher := &fakeInventoryFetcher{doc: db.InventoryDocument{Hosts: []db.InventoryDocumentHost{{Name: "web-01"}}}}
	svc := NewInventorySourceService(store, fetcher, nil, nil)
	read, err := store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
	require.NoError(t, err)
	require.NoError(t, syncAndWait(t, svc, source))

	started, err := svc.SyncScheduled(context.Background(), read, nil)

	require.NoError(t, err)
	assert.False(t, started)
}

func TestInventorySourceService_ScheduledSyncRefusesASourceTurnedOffAfterItWasRead(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	svc := NewInventorySourceService(store, &fakeInventoryFetcher{}, nil, nil)
	read, err := store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
	require.NoError(t, err)
	source.SyncEnabled = false
	require.NoError(t, store.UpdateInventorySource(source))

	started, err := svc.SyncScheduled(context.Background(), read, nil)

	require.NoError(t, err)
	assert.False(t, started)
}

func TestInventorySourceService_ScheduledSyncRefusesASourceWhoseStaleRunEndedAfterItWasRead(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	svc := NewInventorySourceService(store, &fakeInventoryFetcher{}, nil, nil)
	started := svc.now().Add(-2 * db.InventorySourceStaleAfter)
	run, err := store.StartInventorySourceSync(source.ProjectID, source.InventoryID, source.ID, started, started)
	require.NoError(t, err)
	read, err := store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
	require.NoError(t, err)
	require.NoError(t, store.FailInventorySourceSync(source.ProjectID, source.InventoryID, source.ID, run, svc.now(), "interrupted"))

	again, err := svc.SyncScheduled(context.Background(), read, nil)

	require.NoError(t, err)
	assert.False(t, again)
}

func TestInventorySourceService_ScheduledSyncTakesTheSourceWhenASlotIsFree(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	fetcher := &fakeInventoryFetcher{doc: db.InventoryDocument{Hosts: []db.InventoryDocumentHost{{Name: "web-01"}}}, release: make(chan struct{})}
	svc := NewInventorySourceService(store, fetcher, nil, nil)
	release := sync.OnceFunc(func() { close(fetcher.release) })
	t.Cleanup(release)
	busy := source
	for i := range maxInventorySyncsAtOnce {
		busy.Name = fmt.Sprintf("busy-%d", i)
		created, err := store.CreateInventorySource(busy)
		require.NoError(t, err)
		started, err := svc.Sync(created, nil)
		require.NoError(t, err)
		require.True(t, started)
	}
	require.Eventually(t, func() bool { return fetcher.entered.Load() == maxInventorySyncsAtOnce }, 5*time.Second, 5*time.Millisecond)
	started := make(chan bool, 1)

	go func() {
		ok, _ := svc.SyncScheduled(context.Background(), source, nil)
		started <- ok
	}()

	time.Sleep(200 * time.Millisecond)
	queued, err := store.GetInventorySource(source.ProjectID, source.InventoryID, source.ID)
	require.NoError(t, err)
	assert.Empty(t, queued.Status)
	release()
	assert.True(t, <-started)
	waitForSourceSync(t, store, source)
}

func TestInventorySourceService_ScheduledSyncStopsWaitingForASlot(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	svc := NewInventorySourceService(store, &fakeInventoryFetcher{}, nil, nil)
	for range maxInventorySyncsAtOnce {
		svc.slots <- struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	started, err := svc.SyncScheduled(ctx, source, nil)

	require.NoError(t, err)
	assert.False(t, started)
}

func TestInventorySourceScheduler_StartsNothingAfterStop(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	for i := range 20 {
		source.Name = fmt.Sprintf("git-%d", i)
		_, err := store.CreateInventorySource(source)
		require.NoError(t, err)
	}
	fetcher := &fakeInventoryFetcher{err: errors.New("repository is not reachable")}
	scheduler := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), &audittest.Recorder{})
	scheduler.stop()

	scheduler.tick()

	sources, err := store.GetScheduledInventorySources()
	require.NoError(t, err)
	for _, got := range sources {
		assert.Empty(t, got.Status, got.Name)
	}
}

func TestInventorySourceScheduler_FailedSyncRetriesAfterTheInterval(t *testing.T) {
	store, source := createScheduledInventorySource(t)
	fetcher := &fakeInventoryFetcher{err: errors.New("repository is not reachable")}
	rec := &audittest.Recorder{}
	scheduler := NewInventorySourceScheduler(store, store, NewInventorySourceService(store, fetcher, nil, nil), rec)

	scheduler.tick()

	got := waitForSourceSync(t, store, source)
	assert.Equal(t, db.InventorySourceFailed, got.Status)
	scheduler.now = func() time.Time { return got.LastSync.Add(9 * time.Minute) }
	scheduler.tick()
	assert.EqualValues(t, 1, fetcher.entered.Load())
	scheduler.now = func() time.Time { return got.LastSync.Add(10 * time.Minute) }
	scheduler.tick()
	require.Eventually(t, func() bool { return fetcher.entered.Load() == 2 }, 5*time.Second, 5*time.Millisecond)
	waitForSourceSync(t, store, source)
	assert.Empty(t, rec.All())
}
