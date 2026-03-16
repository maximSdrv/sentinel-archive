package controllers

import (
	"context"
	"sync"

	"google.golang.org/protobuf/proto"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/services/conversion"
	"sentinel-archive-api/internal/services/storage"
)

func (s *Controllers) GetAlarmsCountStream() (<-chan *apiv1.AlarmsCountResponse, func()) {
	listener := s.alarmsCountRelay.Listener(1)
	return listener.Ch(), listener.Close
}

func (s *Controllers) GetSuppressionsStream(ctx context.Context) (<-chan *apiv1.Suppression, func()) {
	listener := s.suppressionsRelay.Listener(1)
	s.suppressionsRelay.NotifyCtx(ctx, &apiv1.Suppression{})

	return listener.Ch(), listener.Close
}

func (s *Controllers) GetSuppressionsCountStream(ctx context.Context) (<-chan *apiv1.SuppressionsCountResponse, func()) {
	listener := s.suppressionsCountRelay.Listener(1)
	s.suppressionsCountRelay.NotifyCtx(ctx, &apiv1.SuppressionsCountResponse{})

	return listener.Ch(), listener.Close
}

func (s *Controllers) Alarms(
	ctx context.Context,
	request *apiv1.AlarmsRequest,
	stream chan<- *apiv1.Alarm,
) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("Alarms request")

	defer close(stream)

	sourceID := request.GetSourceId()
	state := storage_service.NewStreamState()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.svcStorage.GetAlarmsStream(ctx, sourceID, request, stream, state)
	}()

	s.svcStorage.PollForNewAlarms(ctx, sourceID, request, stream, state)
	wg.Wait()
}

func (s *Controllers) AlarmsCount(
	ctx context.Context,
	request *apiv1.AlarmsRequest,
	stream chan<- *apiv1.AlarmsCountResponse,
	alarmsCountStream <-chan *apiv1.AlarmsCountResponse,
) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("AlarmsCount request")

	defer close(stream)

	sourceID := request.GetSourceId()
	className := request.GetClassName()
	minTime, maxTime := conversion.BuildDateRange(request)

	sendCount := func() {
		count, err := s.svcDb.GetAlarmsCount(ctx, sourceID, className, minTime, maxTime)
		if err != nil {
			logger.WithError(err).Error("Failed to get alarms count")
			return
		}
		logger.Debugf("Send alarm count: %d", count)
		stream <- &apiv1.AlarmsCountResponse{Count: proto.Uint32(uint32(count))}
	}

	sendCount()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Client disconnected")
			return
		case <-alarmsCountStream:
			sendCount()
		case <-s.shutdownCtx.Done():
			logger.Trace("Global context done")
			return
		}
	}
}

func (s *Controllers) Suppressions(
	ctx context.Context,
	request *apiv1.SuppressionsRequest,
	stream chan<- *apiv1.Suppression,
	suppressionStream <-chan *apiv1.Suppression,
) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("Suppressions request")

	defer close(stream)

	suppressions, err := s.svcDb.GetSuppressions(ctx, request)
	if err != nil {
		logger.WithError(err).Error("Failed to get initial suppressions, will continue streaming updates")
	} else {
		go func() {
			if request.Ascending != nil && *request.Ascending {
				for _, suppression := range suppressions {
					s.sendSuppression(ctx, &suppression)
				}
			} else {
				for i := len(suppressions) - 1; i >= 0; i-- {
					s.sendSuppression(ctx, &(suppressions[i]))
				}
			}
		}()
	}

	for {
		select {
		case <-ctx.Done():
			logger.Info("Client disconnected")
			return
		case suppression := <-suppressionStream:
			logger.Debugf("Send new suppression: %v", suppression)
			stream <- suppression
		case <-s.shutdownCtx.Done():
			logger.Trace("Global context done")
			return
		}
	}
}

func (s *Controllers) SuppressionsCount(
	ctx context.Context,
	request *apiv1.SuppressionsRequest,
	stream chan<- *apiv1.SuppressionsCountResponse,
	suppressionsCountStream <-chan *apiv1.SuppressionsCountResponse,
) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("SuppressionsCount request")

	defer close(stream)

	count, err := s.svcDb.GetSuppressionsCount(ctx, request)
	if err != nil {
		logger.WithError(err).Error("Failed to get initial suppressions count, will continue streaming updates")
	} else {
		go s.suppressionsCountRelay.NotifyCtx(ctx, &apiv1.SuppressionsCountResponse{Count: proto.Uint32(uint32(count))})
	}

	for {
		select {
		case <-ctx.Done():
			logger.Info("Client disconnected")
			return
		case suppressionsCount := <-suppressionsCountStream:
			logger.Debugf("Send new suppression count: %v", suppressionsCount)
			stream <- suppressionsCount
		case <-s.shutdownCtx.Done():
			logger.Trace("Global context done")
			return
		}
	}
}

func (s *Controllers) sendSuppression(ctx context.Context, suppression *models.Suppression) {
	logger := logging.WithCtxFields(ctx)

	logger.Debugf("About to send suppression: %v", suppression)

	apiSuppression := conversion.ToApiSuppression(*suppression)
	s.suppressionsRelay.NotifyCtx(ctx, apiSuppression)
}
