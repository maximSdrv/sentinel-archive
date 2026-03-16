package storage_service

import (
	"context"
	"errors"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

const (
	pollInterval = 1 * time.Minute
)

func (s *Service) GetAlarmsStream(
	ctx context.Context,
	sourceID string,
	request *apiv1.AlarmsRequest,
	stream chan<- *apiv1.Alarm,
	state *StreamState,
) {
	logger := logging.WithCtxFields(ctx)

	queryStart := time.Now()

	err := s.forEachAlarm(ctx, sourceID, request, nil, func(alarm *apiv1.Alarm) error {
		if state.updateState(alarm) {
			select {
			case stream <- alarm:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, ctx.Err()) {
		logger.WithError(err).Error("Failed to load alarms from storage")
	}

	state.seedPollStart(queryStart)
	state.markInitialLoadDone()
}

func (s *Service) PollForNewAlarms(
	ctx context.Context,
	sourceID string,
	request *apiv1.AlarmsRequest,
	stream chan<- *apiv1.Alarm,
	state *StreamState,
) {
	logger := logging.WithCtxFields(ctx)

	if !state.waitForInitialLoad(ctx) {
		logger.Debug("Context canceled before initial load finished, stopping polling")
		return
	}

	pollTicker := time.NewTicker(pollInterval)
	defer pollTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Debug("Context canceled, stopping polling")
			return

		case <-pollTicker.C:
			s.RunProcessBatch(ctx, sourceID, request, state.GetPollStart(), stream, state)
		}
	}
}

func (s *Service) RunProcessBatch(
	ctx context.Context,
	sourceID string,
	request *apiv1.AlarmsRequest,
	minTimestamp *timestamppb.Timestamp,
	stream chan<- *apiv1.Alarm,
	state *StreamState,
) {
	logger := logging.WithCtxFields(ctx)

	var minTime *time.Time
	if minTimestamp != nil {
		t := minTimestamp.AsTime()
		minTime = &t
	}

	count := 0
	err := s.forEachAlarm(ctx, sourceID, request, minTime, func(alarm *apiv1.Alarm) error {
		if state.updateState(alarm) {
			count++
			select {
			case stream <- alarm:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, ctx.Err()) {
		logger.WithError(err).Error("Failed to poll alarms from storage")
	}

	if count > 0 {
		logger.Debugf("Sent %d new alarms from poll", count)
	}
}
