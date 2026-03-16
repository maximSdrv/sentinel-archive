package database

import (
	"strconv"

	"github.com/opticoder/ctx-log/go/ctx_log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sentinel-archive-api/internal/config"
)

var logging = ctx_log.GetLogger(nil)

type Service struct {
	db *gorm.DB
}

func New() (*Service, error) {
	dsn := "host=" + config.Database.DbPgHost +
		" user=" + config.Database.DbPgUser +
		" password=" + config.Database.DbPgPass +
		" dbname=" + config.Database.DbPgName +
		" port=" + strconv.Itoa(config.Database.DbPgPort) +
		" sslmode=disable TimeZone=UTC"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return &Service{db: db}, nil
}

// NewFromDB creates a Service from an existing *gorm.DB — used in integration tests.
func NewFromDB(db *gorm.DB) *Service {
	return &Service{db: db}
}
