package controllers

import (
	"context"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/services/conversion"
)

func (s *Controllers) AddAlarm(
	ctx context.Context,
	alarm *apiv1.Alarm,
) error {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("AddAlarm request")

	s.svcStorage.SendAlarm(ctx, alarm)
	go s.alarmsCountRelay.NotifyCtx(ctx, &apiv1.AlarmsCountResponse{})

	return nil
}

func (s *Controllers) AddSuppressionEvent(
	ctx context.Context,
	suppressionEvent *apiv1.SuppressionEvent,
) error {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("AddSuppressionEvent request")

	if err := s.svcDb.AddSuppressionEvent(ctx, suppressionEvent); err != nil {
		return err
	}

	suppression, err := s.svcDb.GetLastSuppression()
	if err != nil {
		logger.Errorf("Failed to get last suppression: %v", err)
		return err
	}

	if suppression != nil {
		apiSuppression := conversion.ToApiSuppression(*suppression)
		s.suppressionsRelay.NotifyCtx(ctx, apiSuppression)
	}

	return nil
}
