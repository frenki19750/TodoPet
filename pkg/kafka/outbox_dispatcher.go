package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

type OutboxDispatcher struct {
	db       *sqlx.DB
	producer *Producer
}

type outboxMessage struct {
	ID       int64  `db:"id"`
	Topic    string `db:"topic"`
	EventKey string `db:"event_key"`
	Payload  []byte `db:"payload"`
}

func NewOutboxDispatcher(db *sqlx.DB, producer *Producer) *OutboxDispatcher {
	return &OutboxDispatcher{db: db, producer: producer}
}

func (d *OutboxDispatcher) Start(ctx context.Context, batchSize int, pollInterval time.Duration) {
	if batchSize <= 0 {
		batchSize = 20
	}
	if pollInterval <= 0 {
		pollInterval = time.Second
	}

	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			if err := d.dispatchBatch(ctx, batchSize); err != nil {
				logrus.Errorf("outbox dispatch error: %v", err)
			}

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (d *OutboxDispatcher) dispatchBatch(ctx context.Context, batchSize int) error {
	tx, err := d.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `SELECT id, topic, event_key, payload
		FROM outbox_messages
		WHERE published_at IS NULL
		ORDER BY id
		FOR UPDATE SKIP LOCKED
		LIMIT $1`

	var msgs []outboxMessage
	if err = tx.SelectContext(ctx, &msgs, query, batchSize); err != nil {
		return err
	}
	if len(msgs) == 0 {
		return tx.Commit()
	}

	for _, msg := range msgs {
		if err = d.producer.Send(ctx, msg.Topic, msg.EventKey, msg.Payload); err != nil {
			return err
		}

		updateQuery := `UPDATE outbox_messages
			SET published_at = NOW(), attempts = attempts + 1
			WHERE id = $1`
		if _, err = tx.ExecContext(ctx, updateQuery, msg.ID); err != nil {
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	logrus.Debugf("published outbox messages: %d", len(msgs))
	return nil
}

func EnsureOutboxTable(ctx context.Context, db *sqlx.DB) error {
	query := `CREATE TABLE IF NOT EXISTS outbox_messages (
		id BIGSERIAL PRIMARY KEY,
		topic VARCHAR(255) NOT NULL,
		event_key VARCHAR(255) NOT NULL,
		payload JSONB NOT NULL,
		attempts INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		published_at TIMESTAMP NULL
	);`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create outbox table: %w", err)
	}

	indexQuery := `CREATE INDEX IF NOT EXISTS idx_outbox_unpublished
		ON outbox_messages (published_at, id);`
	if _, err := db.ExecContext(ctx, indexQuery); err != nil {
		return fmt.Errorf("create outbox index: %w", err)
	}

	return nil
}
