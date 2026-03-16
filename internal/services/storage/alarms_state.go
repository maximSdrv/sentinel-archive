package storage_service

import (
	"container/list"
	"context"
	"sync"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

const (
	// MaxCachedAlarmIDs limits memory usage for long-lived streams
	MaxCachedAlarmIDs = 10000
)

type StreamState struct {
	mu              sync.Mutex
	sentAlarmIDs    map[string]*list.Element // LRU cache: alarmID -> list element
	recentList      *list.List               // Doubly-linked list for LRU ordering
	latestTimestamp *time.Time
	initialLoadOnce sync.Once
	initialLoadDone chan struct{}
}

func NewStreamState() *StreamState {
	return &StreamState{
		sentAlarmIDs:    make(map[string]*list.Element),
		recentList:      list.New(),
		initialLoadDone: make(chan struct{}),
	}
}

func (state *StreamState) markInitialLoadDone() {
	state.initialLoadOnce.Do(func() {
		close(state.initialLoadDone)
	})
}

// waitForInitialLoad blocks until the initial alarm load completes or ctx is canceled.
// Returns false if ctx was canceled before the load finished.
func (state *StreamState) waitForInitialLoad(ctx context.Context) bool {
	select {
	case <-state.initialLoadDone:
		return true
	case <-ctx.Done():
		return false
	}
}

func (state *StreamState) updateState(alarm *apiv1.Alarm) bool {
	if alarm == nil || alarm.Id == nil {
		return false
	}

	state.mu.Lock()
	defer state.mu.Unlock()

	alarmID := *alarm.Id

	// Check if already sent (duplicate)
	if _, exists := state.sentAlarmIDs[alarmID]; exists {
		return false
	}

	// Add to LRU cache (most recent at front)
	elem := state.recentList.PushFront(alarmID)
	state.sentAlarmIDs[alarmID] = elem

	// Evict oldest if cache exceeds limit
	if state.recentList.Len() > MaxCachedAlarmIDs {
		oldest := state.recentList.Back()
		if oldest != nil {
			state.recentList.Remove(oldest)
			delete(state.sentAlarmIDs, oldest.Value.(string))
		}
	}

	// Track latest timestamp for incremental polling
	if alarm.LastUpdated != nil {
		t := alarm.LastUpdated.AsTime()
		if state.latestTimestamp == nil || t.After(*state.latestTimestamp) {
			state.latestTimestamp = &t
		}
	}

	return true
}

// seedPollStart sets the poll start time only if no alarms were seen during
// initial load. Call this after the initial load completes with the time
// recorded before the load started, so polls skip historical data entirely.
func (state *StreamState) seedPollStart(t time.Time) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.latestTimestamp == nil {
		state.latestTimestamp = &t
	}
}

func (state *StreamState) GetPollStart() *timestamppb.Timestamp {
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.latestTimestamp != nil {
		return timestamppb.New(*state.latestTimestamp)
	}
	return nil
}
