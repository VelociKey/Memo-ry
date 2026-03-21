package domain_test

import (
	"reflect"
	"testing"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestChannelManifest_Instantiation(t *testing.T) {
	manifest := domain.ChannelManifest{
		ID:             "CHAN-001",
		Name:           "TestChannel",
		ActivationTime: time.Now(),
	}

	if manifest.ID != "CHAN-001" {
		t.Errorf("Expected ID 'CHAN-001', got %s", manifest.ID)
	}
}

func TestModels_TagCompliance(t *testing.T) {
	// Verify that critical fields have jebnf tags
	types := []interface{}{
		domain.ChannelManifest{},
		domain.PublisherMetadata{},
		domain.ExecutionConfig{},
		domain.Subscription{},
		domain.ReleaseDelta{},
		domain.TelemetryRecord{},
		domain.SignedEnvelope{},
	}

	for _, obj := range types {
		val := reflect.TypeOf(obj)
		for i := 0; i < val.NumField(); i++ {
			field := val.Field(i)
			tag := field.Tag.Get("jebnf")
			if tag == "" {
				t.Errorf("Struct %s field %s missing 'jebnf' tag", val.Name(), field.Name)
			}
		}
	}
}
