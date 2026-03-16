package database

import (
	"context"
	"time"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/db/models"
	"sentinel-archive-api/internal/services/conversion"
)

func (s *Service) InsertAlarm(ctx context.Context, alarm *apiv1.Alarm) error {
	m, err := conversion.AlarmToModel(alarm)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Create(m).Error
}

func (s *Service) GetAlarmBatch(
	ctx context.Context,
	sourceID, className string,
	minTime, maxTime time.Time,
	limit, offset int,
) ([]models.Alarm, error) {
	query := s.db.WithContext(ctx).Model(&models.Alarm{}).
		Where("detected_at >= ? AND detected_at <= ?", minTime, maxTime).
		Order("detected_at ASC").
		Limit(limit).
		Offset(offset)

	if sourceID != "" {
		query = query.Where("source_id = ?", sourceID)
	}
	if className != "" {
		query = query.Where("class_name = ?", conversion.NormalizeClassName(className))
	}

	var alarms []models.Alarm
	if err := query.Find(&alarms).Error; err != nil {
		return nil, err
	}
	return alarms, nil
}

func (s *Service) GetAlarmsCount(ctx context.Context, sourceID, className string, minTime, maxTime time.Time) (int64, error) {
	logger := logging.WithCtxFields(ctx)

	query := s.db.WithContext(ctx).Model(&models.Alarm{}).
		Where("detected_at >= ? AND detected_at <= ?", minTime, maxTime)

	if sourceID != "" {
		query = query.Where("source_id = ?", sourceID)
	}
	if className != "" {
		query = query.Where("class_name = ?", conversion.NormalizeClassName(className))
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	logger.Debugf("GetAlarmsCount result: %d", count)
	return count, nil
}
