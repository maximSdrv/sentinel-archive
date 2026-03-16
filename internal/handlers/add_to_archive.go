package handlers

import (
	"context"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/emptypb"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func (s *Handlers) AddAlarm(
	ctx context.Context,
	req *connect.Request[apiv1.Alarm],
) (*connect.Response[emptypb.Empty], error) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("Request data: ", req.Msg)

	err := s.controllers.AddAlarm(ctx, req.Msg)
	return connect.NewResponse(&emptypb.Empty{}), err
}

func (s *Handlers) AddSuppressionEvent(
	ctx context.Context,
	req *connect.Request[apiv1.SuppressionEvent],
) (*connect.Response[emptypb.Empty], error) {
	logger := logging.WithCtxFields(ctx)

	logger.Debug("Request data: ", req.Msg)

	err := s.controllers.AddSuppressionEvent(ctx, req.Msg)
	return connect.NewResponse(&emptypb.Empty{}), err
}
