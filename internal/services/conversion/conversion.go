package conversion

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func ToApiSuppression(recordValue models.Suppression) *apiv1.Suppression {
	return &apiv1.Suppression{
		Id:           &recordValue.RecordId,
		JammerId:     &recordValue.JammerId,
		SourceId:     &recordValue.SourceId,
		AlarmClasses: recordValue.AlarmClasses,
		AlarmIds:     recordValue.AlarmIds,
		Channels:     recordValue.Channels,
		StartedAt:    timestamppb.New(recordValue.StartedAt),
		EndedAt:      timestamppb.New(recordValue.EndedAt),
		AttemptCount: &recordValue.AttemptCount}
}
