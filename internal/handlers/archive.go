package handlers

import (
	"context"

	"connectrpc.com/connect"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func (s *Handlers) Alarms(
	ctx context.Context,
	req *connect.Request[apiv1.AlarmsRequest],
	rep *connect.ServerStream[apiv1.Alarm],
) error {
	logger := logging.WithCtxFields(ctx)
	logger.Debug("Request data: ", req.Msg)

	var err error

	stream := make(chan *apiv1.Alarm, 1)

	go s.controllers.Alarms(ctx, req.Msg, stream)

	for alarm := range stream {
		if err = rep.Send(alarm); err != nil {
			break
		}
	}
	return err
}

func (s *Handlers) AlarmsCount(
	ctx context.Context,
	req *connect.Request[apiv1.AlarmsRequest],
	rep *connect.ServerStream[apiv1.AlarmsCountResponse],
) error {
	logger := logging.WithCtxFields(ctx)
	logger.Debug("Request data: ", req.Msg)

	var err error

	stream := make(chan *apiv1.AlarmsCountResponse, 1)

	alarmsCountStream, closer := s.controllers.GetAlarmsCountStream()
	defer closer()

	go s.controllers.AlarmsCount(ctx, req.Msg, stream, alarmsCountStream)

	for alarmsCount := range stream {
		if err = rep.Send(alarmsCount); err != nil {
			break
		}
	}

	return err
}

func (s *Handlers) Suppressions(
	ctx context.Context,
	req *connect.Request[apiv1.SuppressionsRequest],
	rep *connect.ServerStream[apiv1.Suppression],
) error {
	logger := logging.WithCtxFields(ctx)
	logger.Debug("Request data: ", req.Msg)

	var err error

	stream := make(chan *apiv1.Suppression, 1)

	suppressionStream, closer := s.controllers.GetSuppressionsStream(ctx)
	defer closer()

	go s.controllers.Suppressions(ctx, req.Msg, stream, suppressionStream)

	for suppression := range stream {
		if err = rep.Send(suppression); err != nil {
			break
		}
	}
	return err
}

func (s *Handlers) SuppressionsCount(
	ctx context.Context,
	req *connect.Request[apiv1.SuppressionsRequest],
	rep *connect.ServerStream[apiv1.SuppressionsCountResponse],
) error {
	logger := logging.WithCtxFields(ctx)
	logger.Debug("Request data: ", req.Msg)

	var err error

	stream := make(chan *apiv1.SuppressionsCountResponse, 1)

	suppressionsCountStream, closer := s.controllers.GetSuppressionsCountStream(ctx)
	defer closer()

	go s.controllers.SuppressionsCount(ctx, req.Msg, stream, suppressionsCountStream)

	for suppressionsCount := range stream {
		if err = rep.Send(suppressionsCount); err != nil {
			break
		}
	}

	return err
}
