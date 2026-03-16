package database

import (
	"context"
	"time"

	"sentinel-archive-api/internal/db/models"
)

func (s *Service) RemoveOutdatedRecords(ctx context.Context, retentionDays int) error {
	logger := logging.WithCtxFields(ctx)

	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)

	result := s.db.WithContext(ctx).
		Where("ended_at < ? AND ended_at != ?", cutoffDate, time.Time{}).
		Delete(&models.Suppression{})
	if result.Error != nil {
		logger.Errorf("Failed to remove outdated suppressions: %v", result.Error)
		return result.Error
	}
	logger.Infof("Removed %d outdated suppression records (older than %d days)", result.RowsAffected, retentionDays)

	result = s.db.WithContext(ctx).
		Where("created_at < ?", cutoffDate).
		Delete(&models.Alarm{})
	if result.Error != nil {
		logger.Errorf("Failed to remove outdated alarms: %v", result.Error)
		return result.Error
	}
	logger.Infof("Removed %d outdated alarm records (older than %d days)", result.RowsAffected, retentionDays)

	return nil
}
