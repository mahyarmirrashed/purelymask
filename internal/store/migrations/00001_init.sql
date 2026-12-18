-- +goose Up
CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    issuer TEXT NOT NULL,
    subject TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
    default_destination TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    UNIQUE (issuer, subject)
);

CREATE TABLE approved_domains (
    name TEXT PRIMARY KEY
);

CREATE TABLE aliases (
    id INTEGER PRIMARY KEY,
    owner_id INTEGER NOT NULL REFERENCES users (id),
    domain TEXT NOT NULL,
    local_part TEXT NOT NULL,
    destination TEXT NOT NULL,
    site TEXT NOT NULL,
    note TEXT NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('pending', 'enabled', 'disabled', 'deleted')),
    routing_rule_id INTEGER,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (domain, local_part)
);

-- +goose StatementBegin
CREATE TRIGGER aliases_deleted_is_final BEFORE UPDATE ON aliases WHEN old.state = 'deleted'
BEGIN
    SELECT RAISE(ABORT, 'alias is deleted');
END;
-- +goose StatementEnd
