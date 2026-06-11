package queue

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
	"github.com/rs/zerolog/log"
)

// ServiceBusQueue is the Azure Service Bus implementation of Queue.
//
// Topic/subscription topology is expected to exist already (created via
// Terraform): one Service Bus topic per Queue topic, with a single subscription
// named after subscriptionName. Dead-lettering is handled natively by Service
// Bus once a message exceeds its MaxDeliveryCount (configure to MaxDeliveryAttempts).
type ServiceBusQueue struct {
	client           *azservicebus.Client
	subscriptionName string

	mu      sync.Mutex
	senders map[string]*azservicebus.Sender
}

// NewServiceBus builds a Service Bus queue from a connection string.
func NewServiceBus(connectionString, subscriptionName string) (*ServiceBusQueue, error) {
	if connectionString == "" {
		return nil, errors.New("service bus connection string is required")
	}
	client, err := azservicebus.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		return nil, fmt.Errorf("service bus client: %w", err)
	}
	return &ServiceBusQueue{
		client:           client,
		subscriptionName: subscriptionName,
		senders:          make(map[string]*azservicebus.Sender),
	}, nil
}

func (q *ServiceBusQueue) Publish(ctx context.Context, topic string, message []byte) error {
	sender, err := q.sender(topic)
	if err != nil {
		return err
	}
	return sender.SendMessage(ctx, &azservicebus.Message{Body: message}, nil)
}

func (q *ServiceBusQueue) Subscribe(ctx context.Context, topic string, handler Handler) error {
	receiver, err := q.client.NewReceiverForSubscription(topic, q.subscriptionName, nil)
	if err != nil {
		return fmt.Errorf("service bus receiver for %q: %w", topic, err)
	}

	go func() {
		defer func() { _ = receiver.Close(context.Background()) }()
		for {
			if ctx.Err() != nil {
				return
			}
			msgs, err := receiver.ReceiveMessages(ctx, 1, nil)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Ctx(ctx).Error().Str("topic", topic).Err(err).Msg("service bus receive failed")
				continue
			}
			for _, msg := range msgs {
				q.process(ctx, topic, receiver, handler, msg)
			}
		}
	}()
	return nil
}

// process invokes the handler and settles the message. On handler error the
// message is abandoned (redelivered); Service Bus auto-dead-letters once the
// delivery count exceeds the configured maximum.
func (q *ServiceBusQueue) process(
	ctx context.Context, topic string,
	receiver *azservicebus.Receiver, handler Handler, msg *azservicebus.ReceivedMessage,
) {
	if err := handler(ctx, msg.Body); err != nil {
		log.Ctx(ctx).Warn().
			Str("topic", topic).
			Int64("delivery_count", int64(msg.DeliveryCount)).
			Err(err).
			Msg("handler failed; abandoning for redelivery")

		if msg.DeliveryCount >= MaxDeliveryAttempts {
			_ = receiver.DeadLetterMessage(ctx, msg, &azservicebus.DeadLetterOptions{
				Reason:           ptr("max delivery attempts exceeded"),
				ErrorDescription: ptr(err.Error()),
			})
			return
		}
		_ = receiver.AbandonMessage(ctx, msg, nil)
		return
	}
	if err := receiver.CompleteMessage(ctx, msg, nil); err != nil {
		log.Ctx(ctx).Error().Str("topic", topic).Err(err).Msg("failed to complete message")
	}
}

func (q *ServiceBusQueue) sender(topic string) (*azservicebus.Sender, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if s, ok := q.senders[topic]; ok {
		return s, nil
	}
	s, err := q.client.NewSender(topic, nil)
	if err != nil {
		return nil, fmt.Errorf("service bus sender for %q: %w", topic, err)
	}
	q.senders[topic] = s
	return s, nil
}

// Close releases all senders and the underlying client.
func (q *ServiceBusQueue) Close() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, s := range q.senders {
		_ = s.Close(context.Background())
	}
	return q.client.Close(context.Background())
}

func ptr[T any](v T) *T { return &v }
