package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Suppression struct {
	gorm.Model
	RecordId     string
	JammerId     string
	SourceId     string
	AlarmClasses pq.StringArray `gorm:"type:text[]"`
	AlarmIds     pq.StringArray `gorm:"type:text[]"`
	Channels     pq.StringArray `gorm:"type:text[]"`
	StartedAt    time.Time
	EndedAt      time.Time
	AttemptCount uint32
}
