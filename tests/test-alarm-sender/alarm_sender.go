package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "sentinel-archive-api/internal/generated/api/proto"
	"sentinel-archive-api/internal/generated/api/proto/apiv1connect"
)

type Sensor struct {
	ID   string
	Name string
}

func main() {
	serverURL := flag.String("server", "http://localhost:8990", "dds-archive server URL")
	intervalStr := flag.String("interval", "1s", "interval between alarm sends (e.g., 1s, 5s, 10s)")
	numSensors := flag.Int("sensors", 3, "number of simulated sensors")

	flag.Parse()

	interval, err := time.ParseDuration(*intervalStr)
	if err != nil {
		log.Fatalf("Invalid interval format: %v", err)
	}

	sensors := make([]Sensor, *numSensors)
	for i := 0; i < *numSensors; i++ {
		sensors[i] = Sensor{
			ID:   uuid.New().String(),
			Name: fmt.Sprintf("Sensor-%d", i+1),
		}
	}

	log.Printf("Starting alarm sender test")
	log.Printf("Server: %s", *serverURL)
	log.Printf("Interval: %s", interval)
	log.Printf("Sensors: %d", *numSensors)
	for _, sensor := range sensors {
		log.Printf("  %s: %s", sensor.Name, sensor.ID)
	}

	httpClient := &http.Client{}
	client := apiv1connect.NewAddToArchiveServiceClient(httpClient, *serverURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sensorIndex := 0
	alarmCount := 0

	log.Println("Starting to send alarms... Press Ctrl+C to stop")

	for {
		select {
		case <-ctx.Done():
			log.Printf("\nStopping... Sent %d alarms total", alarmCount)
			return
		case <-ticker.C:
			sensor := sensors[sensorIndex]
			alarm := generateAlarm(sensor)

			if err := sendAlarm(ctx, client, alarm); err != nil {
				log.Printf("Error sending alarm from %s: %v", sensor.Name, err)
			} else {
				alarmCount++
				log.Printf("[%d] Sent alarm from %s (source_id: %s..., class: %s)",
					alarmCount, sensor.Name, sensor.ID[:8], alarm.GetClassName())
			}

			sensorIndex = (sensorIndex + 1) % len(sensors)
		}
	}
}

func generateAlarm(sensor Sensor) *apiv1.Alarm {
	alarmID := uuid.New().String()
	now := timestamppb.Now()

	targetClasses := []string{
		"DRONE",
		"CAR",
		"HUMAN",
		"TRUCK",
		"MOTORCYCLE",
		"BOAT",
	}
	className := targetClasses[rand.Intn(len(targetClasses))]

	frequencies := []float64{
		2400.0 + rand.Float64()*100.0, // 2.4 GHz band
		5800.0 + rand.Float64()*100.0, // 5.8 GHz band
	}

	detectCount := uint32(1 + rand.Intn(10))

	return &apiv1.Alarm{
		Id:          &alarmID,
		SourceId:    &sensor.ID,
		ClassName:   &className,
		Frequencies: frequencies,
		DetectedAt:  now,
		DetectCount: &detectCount,
		LastUpdated: now,
	}
}

func sendAlarm(ctx context.Context, client apiv1connect.AddToArchiveServiceClient, alarm *apiv1.Alarm) error {
	req := connect.NewRequest(alarm)
	_, err := client.AddAlarm(ctx, req)
	return err
}
