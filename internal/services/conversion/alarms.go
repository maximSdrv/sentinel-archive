package conversion

import (
	"fmt"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func AlarmToModel(alarm *apiv1.Alarm) (*models.Alarm, error) {
	if alarm == nil {
		return nil, fmt.Errorf("alarm is nil")
	}
	if alarm.Id == nil || *alarm.Id == "" {
		return nil, fmt.Errorf("alarm ID is empty")
	}
	if alarm.SourceId == nil || *alarm.SourceId == "" {
		return nil, fmt.Errorf("alarm source ID is empty")
	}

	detectedAt := time.Now()
	if alarm.DetectedAt != nil {
		detectedAt = alarm.DetectedAt.AsTime()
	}
	lastUpdated := detectedAt
	if alarm.LastUpdated != nil {
		lastUpdated = alarm.LastUpdated.AsTime()
	}

	return &models.Alarm{
		ID:          *alarm.Id,
		SourceID:    *alarm.SourceId,
		ClassName:   alarm.GetClassName(),
		DetectedAt:  detectedAt,
		LastUpdated: lastUpdated,
		DetectCount: alarm.GetDetectCount(),
		Frequencies: alarm.GetFrequencies(),
	}, nil
}

func ModelToAlarm(m *models.Alarm) *apiv1.Alarm {
	if m == nil {
		return nil
	}

	detectCount := m.DetectCount
	return &apiv1.Alarm{
		Id:          &m.ID,
		SourceId:    &m.SourceID,
		ClassName:   &m.ClassName,
		DetectedAt:  timestamppb.New(m.DetectedAt),
		LastUpdated: timestamppb.New(m.LastUpdated),
		DetectCount: &detectCount,
		Frequencies: m.Frequencies,
	}
}

func NormalizeClassName(className string) string {
	return strings.ToUpper(className)
}
