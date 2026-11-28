package dontforget_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/internal/registry"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// brokers and registryURL point at the Kafka stack that TestMain starts for the package.
var (
	brokers     []string
	registryURL string
)

// TestMain starts one Kafka broker and Schema Registry for the package, and stops them after the tests.
func TestMain(m *testing.M) {
	stack, err := kafkastack.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not start Kafka:", err)
		os.Exit(1)
	}
	brokers = []string{stack.Bootstrap}
	registryURL = stack.RegistryURL
	code := m.Run()
	stack.Stop()
	os.Exit(code)
}

func schemaRegistry() *registry.Client {
	return registry.New(registryURL)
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
