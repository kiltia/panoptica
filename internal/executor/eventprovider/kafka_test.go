package eventprovider

import(
	"crawler/internal/executor/config"
	"crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"testing"
)

func TestKafkaEventProvider_routeMessage(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		producer *kafka.Producer
		consumer *kafka.Consumer
		cfg      *config.KafkaConfig
		// Named input parameters for target function.
		eventType messaging.EventType
		channels  *eventprocessing.ChannelState
		m         *kafka.Message
		wantErr   bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := NewKafkaEventProvider(tt.producer, tt.consumer, tt.cfg)
			gotErr := k.routeMessage(tt.eventType, tt.channels, tt.m)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("routeMessage() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("routeMessage() succeeded unexpectedly")
			}
		})
	}
}

