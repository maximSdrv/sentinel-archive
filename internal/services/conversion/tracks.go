package conversion

import (
	"time"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func BuildDateRange(request *apiv1.AlarmsRequest) (minTime, maxTime time.Time) {
	d := time.Now().UTC()
	hasDate := request != nil && request.Date != nil
	if hasDate {
		d = request.Date.AsTime()
	}

	year, month, day := d.Date()
	maxTime = time.Date(year, month, day, 23, 59, 59, 999999999, time.UTC)
	if hasDate {
		minTime = d
	} else {
		minTime = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}

	return
}
