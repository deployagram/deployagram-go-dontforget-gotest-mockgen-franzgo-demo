package dontforget_test

import (
	"context"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/internal/registry"
	"github.com/deployagram/deployagram-go/gotest"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// TestMain starts the Collector, then the Kafka broker and Schema Registry, and points the Collector at them.
func TestMain(m *testing.M) {
	options := kafkastack.EnvironmentOptions()
	options.NoProxy = true
	os.Exit(gotest.MainWith(m, options, kafkastack.BeforeRun))
}

// kafkaBrokers returns the broker that BeforeRun started for the run.
func kafkaBrokers() []string {
	return []string{kafkastack.Current().Bootstrap}
}

func schemaRegistry() *registry.Client {
	return registry.New(kafkastack.Current().RegistryURL)
}

// schemaIDFor registers the suggestion schema under the topic's value subject, as Confluent names it,
// and returns its id, which the producer writes into each message.
func schemaIDFor(t *testing.T, topic string) int {
	t.Helper()
	schema, err := os.ReadFile("resources/dont_forget_message.avsc")
	if err != nil {
		t.Fatal(err)
	}
	id, err := schemaRegistry().Register(context.Background(), topic+"-value", string(schema))
	if err != nil {
		t.Fatal(err)
	}
	return id
}
