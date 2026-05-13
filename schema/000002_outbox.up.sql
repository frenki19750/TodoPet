CREATE TABLE IF NOT EXISTS outbox_messages
(
    id           bigserial    not null primary key,
    topic        varchar(255) not null,
    event_key    varchar(255) not null,
    payload      jsonb        not null,
    attempts     int          not null default 0,
    created_at   timestamp    not null default now(),
    published_at timestamp
);

CREATE INDEX IF NOT EXISTS idx_outbox_unpublished ON outbox_messages (published_at, id);
