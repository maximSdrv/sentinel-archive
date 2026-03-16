package controllers

import (
	"context"

	"github.com/opticoder/ctx-log/go/ctx_log"
	"github.com/teivah/broadcast"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/services/database"
	"sentinel-archive-api/internal/services/storage"
)

var logging = ctx_log.GetLogger(nil)

type Controllers struct {
	svcDb                  *database.Service
	svcStorage             *storage_service.Service
	shutdownCtx            context.Context

	alarmsCountRelay       *broadcast.Relay[*apiv1.AlarmsCountResponse]
	suppressionsRelay      *broadcast.Relay[*apiv1.Suppression]
	suppressionsCountRelay *broadcast.Relay[*apiv1.SuppressionsCountResponse]
}

func New(ctx context.Context, svcDb *database.Service, svcStorage *storage_service.Service) *Controllers {
	return &Controllers{
		svcDb:                  svcDb,
		svcStorage:             svcStorage,
		shutdownCtx:            ctx,
		alarmsCountRelay:       broadcast.NewRelay[*apiv1.AlarmsCountResponse](),
		suppressionsRelay:      broadcast.NewRelay[*apiv1.Suppression](),
		suppressionsCountRelay: broadcast.NewRelay[*apiv1.SuppressionsCountResponse](),
	}
}
