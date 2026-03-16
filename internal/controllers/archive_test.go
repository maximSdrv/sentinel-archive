package controllers

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/teivah/broadcast"
	"google.golang.org/protobuf/proto"

	"sentinel-archive-api/internal/db/models"
	apiv1 "sentinel-archive-api/internal/generated/api/proto"
)

func TestGetSuppressionsStream(t *testing.T) {
	ctrl := &Controllers{
		suppressionsRelay: broadcast.NewRelay[*apiv1.Suppression](),
	}

	ctx := context.Background()

	stream, close := ctrl.GetSuppressionsStream(ctx)
	defer close()

	assert.NotNil(t, stream)

	select {
	case msg := <-stream:
		assert.NotNil(t, msg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Expected to receive initial message")
	}
}

func TestGetSuppressionsCountStream(t *testing.T) {
	ctrl := &Controllers{
		suppressionsCountRelay: broadcast.NewRelay[*apiv1.SuppressionsCountResponse](),
	}

	ctx := context.Background()

	stream, close := ctrl.GetSuppressionsCountStream(ctx)
	defer close()

	assert.NotNil(t, stream)

	select {
	case msg := <-stream:
		assert.NotNil(t, msg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Expected to receive initial message")
	}
}

func TestGetAlarmsCountStream(t *testing.T) {
	ctrl := &Controllers{
		alarmsCountRelay: broadcast.NewRelay[*apiv1.AlarmsCountResponse](),
	}

	stream, c := ctrl.GetAlarmsCountStream()
	defer c()

	assert.NotNil(t, stream)

	// The stream shouldn't send an initial message (unlike suppressions streams)
	select {
	case <-stream:
		t.Fatal("Should not receive a message immediately")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestSendSuppression(t *testing.T) {
	ctrl := &Controllers{
		suppressionsRelay: broadcast.NewRelay[*apiv1.Suppression](),
	}

	ctx := context.Background()

	listener := ctrl.suppressionsRelay.Listener(1)
	defer listener.Close()

	testSuppression := &models.Suppression{
		RecordId:  "test-record-123",
		JammerId:  "test-jammer-456",
		SourceId:  "test-source-789",
		StartedAt: time.Now(),
		EndedAt:   time.Now().Add(1 * time.Hour),
	}

	ctrl.sendSuppression(ctx, testSuppression)

	select {
	case received := <-listener.Ch():
		require.NotNil(t, received)
		assert.Equal(t, "test-record-123", received.GetId())
		assert.Equal(t, "test-jammer-456", received.GetJammerId())
		assert.Equal(t, "test-source-789", received.GetSourceId())
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Expected to receive suppression")
	}
}

func TestBroadcastRelayBasics(t *testing.T) {
	relay := broadcast.NewRelay[*apiv1.AlarmsCountResponse]()

	listener1 := relay.Listener(1)
	listener2 := relay.Listener(1)
	defer listener1.Close()
	defer listener2.Close()

	ctx := context.Background()

	testMsg := &apiv1.AlarmsCountResponse{Count: proto.Uint32(42)}
	relay.NotifyCtx(ctx, testMsg)

	select {
	case msg := <-listener1.Ch():
		assert.Equal(t, uint32(42), msg.GetCount())
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Listener 1 should have received message")
	}

	select {
	case msg := <-listener2.Ch():
		assert.Equal(t, uint32(42), msg.GetCount())
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Listener 2 should have received message")
	}
}
