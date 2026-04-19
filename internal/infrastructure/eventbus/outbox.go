package eventbus

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type event struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Topic     string    `json:"topic"`
	Payload   any       `json:"payload"`
}

type Outbox struct {
	db       *sql.DB
	eventbus *InMemory
}

func NewOutbox(db *sql.DB, eventbus *InMemory) *Outbox {
	return &Outbox{
		db:       db,
		eventbus: eventbus,
	}
}

func (o *Outbox) RunRelay(ctx context.Context, tableName string, batchSize int, interval time.Duration) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Printf("[Outbox Relay] gracefully shutdown..\n")
				return

			default:
			}

			events, err := o.fetchPendingEvents(ctx, tableName, batchSize)
			if err != nil {
				fmt.Printf("[Outbox Relay] failed to fetch events: %v\n", err)
				return
			}

			publishedEventIds := []string{}
			for _, event := range events {
				err := o.eventbus.Publish(ctx, event.Topic, event.ID, event.Payload)
				if err != nil {
					fmt.Printf("[Outbox Relay] failed to publish event: %+v error: %v\n", event, err)
					return
				}

				publishedEventIds = append(publishedEventIds, event.ID)
			}

			if len(publishedEventIds) > 0 {
				err := o.deletePublishedEvents(ctx, tableName, publishedEventIds)
				if err != nil {
					fmt.Printf("[Outbox Relay] failed to delete published events. ids: %v, error: %v\n", publishedEventIds, err)
				}
			}

			time.Sleep(interval)
		}
	}()
}

func (o *Outbox) fetchPendingEvents(ctx context.Context, tableName string, batchSize int) ([]event, error) {
	query := `SELECT id, created_at, topic, payload FROM $1 ORDER BY created_at ASC LIMIT $2`
	rows, err := o.db.QueryContext(ctx, query, tableName, batchSize)
	if err != nil {
		return nil, fmt.Errorf("[Outbox Relay] query pending events. %w", err)
	}
	defer rows.Close()

	events := []event{}
	for rows.Next() {
		e := event{}
		if err := rows.Scan(&e.ID, &e.CreatedAt, &e.Topic, &e.Payload); err != nil {
			return nil, fmt.Errorf("[Outbox Relay] failed to scan event. %w", err)
		}

		events = append(events, e)
	}

	return events, nil
}

func (o *Outbox) deletePublishedEvents(ctx context.Context, tableName string, eventIDs []string) error {
	deleteQuery := `DELETE FROM $1 WHERE id IN ($2)`
	_, err := o.db.ExecContext(ctx, deleteQuery, tableName, eventIDs)
	if err != nil {
		return fmt.Errorf("[Outbox Relay] failed to delete published events. %w", err)
	}

	return nil
}
