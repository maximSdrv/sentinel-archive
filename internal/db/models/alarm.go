package models

import (
	"time"

	"github.com/lib/pq"
)

type Alarm struct {
	ID          string         `gorm:"primarykey;column:id"`
	SourceID    string         `gorm:"column:source_id;index"`
	ClassName   string         `gorm:"column:class_name"`
	DetectedAt  time.Time      `gorm:"column:detected_at;index"`
	LastUpdated time.Time      `gorm:"column:last_updated"`
	DetectCount uint32         `gorm:"column:detect_count"`
	Frequencies pq.Float64Array `gorm:"column:frequencies;type:float8[]"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
}
