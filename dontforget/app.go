package dontforget

import (
	"context"
	"fmt"
	"log"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/internal/registry"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Config says where the application reads from and where it sends emails.
type Config struct {
	Brokers  []string
	Topic    string
	Group    string
	Registry *registry.Client
	Mailer   EmailSender
	// Hooks are added to the Kafka client. The application has none; a test may add some.
	Hooks []kgo.Hook
}

// App is a running consumer.
type App struct {
	client *kgo.Client
	cancel context.CancelFunc
	done   chan struct{}
}

// Start joins the consumer group and reads the topic from its first message, so no message is missed.
func Start(ctx context.Context, cfg Config) (*App, error) {
	opts := []kgo.Opt{
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumerGroup(cfg.Group),
		kgo.ConsumeTopics(cfg.Topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	}
	if len(cfg.Hooks) > 0 {
		opts = append(opts, kgo.WithHooks(cfg.Hooks...))
	}
	client, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, err
	}
	loopCtx, cancel := context.WithCancel(ctx)
	app := &App{client: client, cancel: cancel, done: make(chan struct{})}
	go app.run(loopCtx, cfg)
	return app, nil
}

// Stop leaves the group and waits for the loop to end.
func (a *App) Stop() {
	a.cancel()
	a.client.Close()
	<-a.done
}

func (a *App) run(ctx context.Context, cfg Config) {
	defer close(a.done)
	for {
		fetches := a.client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			return
		}
		for _, err := range fetches.Errors() {
			log.Printf("dontforget: fetch error on %s/%d: %v", err.Topic, err.Partition, err.Err)
		}
		fetches.EachRecord(func(record *kgo.Record) {
			if err := handle(ctx, cfg, record); err != nil {
				log.Printf("dontforget: could not process the message at offset %d: %v", record.Offset, err)
			}
		})
	}
}

// handle decodes one message and emails the suggestion.
func handle(ctx context.Context, cfg Config, record *kgo.Record) error {
	if record.Value == nil {
		return nil
	}
	var message SuggestionMessage
	if err := cfg.Registry.Decode(ctx, record.Value, &message); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return cfg.Mailer.SendEmail(ctx, EmailFor(message))
}
