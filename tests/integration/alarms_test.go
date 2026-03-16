package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/services/database"
	"sentinel-archive-api/internal/services/storage"
)

func newAlarm(sourceID string, detectedAt time.Time, detectCount uint32) *apiv1.Alarm {
	id := uuid.New().String()
	className := "DRONE"
	lastUpdated := detectedAt.Add(time.Duration(detectCount-1) * time.Second)
	return &apiv1.Alarm{
		Id:          &id,
		SourceId:    &sourceID,
		ClassName:   &className,
		DetectedAt:  timestamppb.New(detectedAt),
		LastUpdated: timestamppb.New(lastUpdated),
		DetectCount: &detectCount,
		Frequencies: []float64{433.5, 915.0},
	}
}

func newSvc() *database.Service {
	return database.NewFromDB(testDB)
}

// TestAddAlarm_GetAlarms verifies the add→retrieve round-trip preserves all fields.
func TestAddAlarm_GetAlarms(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()

	sourceID := uuid.New().String()
	now := time.Now().UTC().Truncate(time.Second)
	alarm := newAlarm(sourceID, now, 8)

	require.NoError(t, svc.InsertAlarm(ctx, alarm))

	batch, err := svc.GetAlarmBatch(ctx, sourceID, "", now.Add(-time.Minute), now.Add(time.Minute), 100, 0)
	require.NoError(t, err)
	require.Len(t, batch, 1)

	got := batch[0]
	assert.Equal(t, alarm.GetId(), got.ID)
	assert.Equal(t, sourceID, got.SourceID)
	assert.Equal(t, "DRONE", got.ClassName)
	assert.Equal(t, uint32(8), got.DetectCount)
	assert.Equal(t, []float64{433.5, 915.0}, []float64(got.Frequencies))
	assert.WithinDuration(t, now, got.DetectedAt, time.Second)
}

// TestGetAlarmsCount verifies count filters by date, sourceID, and className.
func TestGetAlarmsCount(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()

	sourceID := uuid.New().String()
	now := time.Now().UTC().Truncate(time.Second)

	for i := range 3 {
		alarm := newAlarm(sourceID, now.Add(time.Duration(i)*time.Second), 1)
		require.NoError(t, svc.InsertAlarm(ctx, alarm))
	}

	// Different source — should not be counted
	otherAlarm := newAlarm(uuid.New().String(), now, 1)
	require.NoError(t, svc.InsertAlarm(ctx, otherAlarm))

	count, err := svc.GetAlarmsCount(ctx, sourceID, "", now.Add(-time.Minute), now.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)

	// Filter by className — none match
	count, err = svc.GetAlarmsCount(ctx, sourceID, "CAR", now.Add(-time.Minute), now.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

// TestGetAlarmBatch_Pagination verifies offset/limit pagination.
func TestGetAlarmBatch_Pagination(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()

	sourceID := uuid.New().String()
	now := time.Now().UTC().Truncate(time.Second)

	for i := range 5 {
		alarm := newAlarm(sourceID, now.Add(time.Duration(i)*time.Second), 1)
		require.NoError(t, svc.InsertAlarm(ctx, alarm))
	}

	page1, err := svc.GetAlarmBatch(ctx, sourceID, "", now.Add(-time.Minute), now.Add(time.Minute), 3, 0)
	require.NoError(t, err)
	assert.Len(t, page1, 3)

	page2, err := svc.GetAlarmBatch(ctx, sourceID, "", now.Add(-time.Minute), now.Add(time.Minute), 3, 3)
	require.NoError(t, err)
	assert.Len(t, page2, 2)

	// No overlap between pages
	ids1 := make(map[string]bool)
	for _, a := range page1 {
		ids1[a.ID] = true
	}
	for _, a := range page2 {
		assert.False(t, ids1[a.ID], "pages should not overlap")
	}
}

// TestStreaming_LRUDeduplication verifies the same alarm is not sent twice.
func TestStreaming_LRUDeduplication(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()

	sourceID := uuid.New().String()
	now := time.Now().UTC().Truncate(time.Second)
	alarm := newAlarm(sourceID, now, 1)
	require.NoError(t, svc.InsertAlarm(ctx, alarm))

	storageSvc := storage_service.New(svc)
	state := storage_service.NewStreamState()
	stream := make(chan *apiv1.Alarm, 10)

	request := &apiv1.AlarmsRequest{
		Date: timestamppb.New(now),
	}

	// Initial load
	storageSvc.GetAlarmsStream(ctx, sourceID, request, stream, state)

	// Poll should not re-send the same alarm
	pollCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	storageSvc.PollForNewAlarms(pollCtx, sourceID, request, stream, state)

	close(stream)

	var received []*apiv1.Alarm
	for a := range stream {
		received = append(received, a)
	}

	assert.Len(t, received, 1, "alarm should be sent exactly once")
}

// TestStreaming_PollDetectsNewAlarm verifies that a new alarm added after initial load
// is picked up by the next poll.
func TestStreaming_PollDetectsNewAlarm(t *testing.T) {
	ctx := context.Background()
	svc := newSvc()

	sourceID := uuid.New().String()
	now := time.Now().UTC().Truncate(time.Second)

	storageSvc := storage_service.New(svc)
	state := storage_service.NewStreamState()
	stream := make(chan *apiv1.Alarm, 10)

	request := &apiv1.AlarmsRequest{
		Date: timestamppb.New(now),
	}

	// Initial load — no alarms yet
	storageSvc.GetAlarmsStream(ctx, sourceID, request, stream, state)

	// Insert alarm after initial load
	alarm := newAlarm(sourceID, now.Add(time.Second), 1)
	require.NoError(t, svc.InsertAlarm(ctx, alarm))

	// Run processBatch directly (simulates one poll tick)
	storageSvc.RunProcessBatch(ctx, sourceID, request, state.GetPollStart(), stream, state)

	close(stream)

	var received []*apiv1.Alarm
	for a := range stream {
		received = append(received, a)
	}

	require.Len(t, received, 1)
	assert.Equal(t, alarm.GetId(), received[0].GetId())
}
