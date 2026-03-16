package database

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func (s *Service) addNewSuppression(suppressionEvent *apiv1.SuppressionEvent) error {
	suppression := &models.Suppression{
		RecordId:     uuid.NewString(),
		JammerId:     *suppressionEvent.JammerId,
		SourceId:     *suppressionEvent.SourceId,
		AlarmClasses: suppressionEvent.AlarmClasses,
		AlarmIds:     suppressionEvent.AlarmIds,
		Channels:     suppressionEvent.Channels,
		StartedAt:    suppressionEvent.Timestamp.AsTime(),
		AttemptCount: 1,
	}

	if err := s.db.Create(suppression).Error; err != nil {
		return fmt.Errorf("failed to create suppression record: %w", err)
	}

	return nil
}

func (s *Service) AddSuppressionEvent(ctx context.Context, suppressionEvent *apiv1.SuppressionEvent) error {
	logger := logging.WithCtxFields(ctx)

	var timeThreshold = time.Minute
	var suppressions []models.Suppression

	if err := s.db.Model(&models.Suppression{}).
		Where("jammer_id = ?", *suppressionEvent.JammerId).
		Order("started_at DESC").
		Find(&suppressions).Error; err != nil {
		return fmt.Errorf("failed to query suppressions: %w", err)
	}

	if len(suppressions) > 0 {
		suppression := suppressions[0]

		for _, alarmClass := range suppressionEvent.AlarmClasses {
			if !slices.Contains(suppression.AlarmClasses, alarmClass) {
				suppression.AlarmClasses = append(suppression.AlarmClasses, alarmClass)
			}
		}

		for _, alarmId := range suppressionEvent.AlarmIds {
			if !slices.Contains(suppression.AlarmIds, alarmId) {
				suppression.AlarmIds = append(suppression.AlarmIds, alarmId)
			}
		}

		for _, channel := range suppressionEvent.Channels {
			if !slices.Contains(suppression.Channels, channel) {
				suppression.Channels = append(suppression.Channels, channel)
			}
		}

		if *suppressionEvent.Working == false {
			suppression.EndedAt = suppressionEvent.Timestamp.AsTime()
			if err := s.db.Save(&suppression).Error; err != nil {
				logger.WithError(err).Error("Failed to update suppression end time")
				return err
			}
			logger.Debug("Existing suppression record updated: end time written")
		} else if suppression.StartedAt.Add(timeThreshold).After(suppressionEvent.Timestamp.AsTime()) {
			suppression.EndedAt = time.Time{}
			suppression.AttemptCount++
			if err := s.db.Save(&suppression).Error; err != nil {
				logger.WithError(err).Error("Failed to update suppression attempt count")
				return err
			}
			logger.Debug("Existing suppression record updated: suppression started again")
		} else {
			if err := s.addNewSuppression(suppressionEvent); err != nil {
				return err
			}
			logger.Debug("New suppression record added")
		}
	} else {
		if err := s.addNewSuppression(suppressionEvent); err != nil {
			return err
		}
		logger.Debug("New suppression record added")
	}

	return nil
}

func (s *Service) GetSuppressions(ctx context.Context, request *apiv1.SuppressionsRequest) ([]models.Suppression, error) {
	logger := logging.WithCtxFields(ctx)

	query, err := s.buildSuppressionsQuery(request)
	if err != nil {
		logger.WithError(err).Error("Failed to build suppressions query")
		return nil, err
	}

	var suppressions []models.Suppression
	if err = query.Find(&suppressions).Error; err != nil {
		logger.WithError(err).Error("Failed to query suppressions")
		return nil, err
	}

	logger.Debugf("Selected %v suppressions", len(suppressions))
	return suppressions, nil
}

func (s *Service) GetSuppressionsCount(ctx context.Context, request *apiv1.SuppressionsRequest) (int64, error) {
	logger := logging.WithCtxFields(ctx)

	query, err := s.buildSuppressionsQuery(request)
	if err != nil {
		logger.WithError(err).Error("Failed to build suppressions query")
		return 0, err
	}

	var count int64
	if err = query.Count(&count).Error; err != nil {
		logger.WithError(err).Error("Failed to count suppressions")
		return 0, err
	}

	logger.Debugf("Selected %v suppressions", count)
	return count, nil
}

func (s *Service) GetLastSuppression() (*models.Suppression, error) {
	var suppression models.Suppression
	if err := s.db.Model(&models.Suppression{}).Order("started_at DESC").First(&suppression).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get last suppression: %w", err)
	}
	return &suppression, nil
}

func (s *Service) buildSuppressionsQuery(request *apiv1.SuppressionsRequest) (*gorm.DB, error) {
	query := s.db.Model(&models.Suppression{})

	if request.Date != nil {
		requestDate := request.Date.AsTime()
		startOfDay := requestDate.Truncate(24 * time.Hour)
		endOfDay := startOfDay.Add(24*time.Hour - time.Nanosecond)

		query = query.Where("started_at <= ? AND (ended_at >= ? OR ended_at = ?)", endOfDay, startOfDay, time.Time{})
	}

	if request.SourceId != nil {
		query = query.Where("source_id = ?", *request.SourceId)
	}

	return query, nil
}
