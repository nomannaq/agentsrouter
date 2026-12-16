-- +goose Up
CREATE TABLE orgs (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name           text        NOT NULL,
    region_policy  text        NOT NULL DEFAULT 'eu',
    balance_micro  bigint      NOT NULL DEFAULT 0,
    reserved_micro bigint      NOT NULL DEFAULT 0,
    floor_micro    bigint      NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT reserved_nonneg CHECK (reserved_micro >= 0),
    CONSTRAINT within_floor    CHECK (balance_micro - reserved_micro >= floor_micro)
);

CREATE TABLE api_keys (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    org_id     bigint      NOT NULL REFERENCES orgs (id),
    prefix     text        NOT NULL UNIQUE,
    hash       bytea       NOT NULL,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz
);

-- +goose Down
DROP TABLE api_keys;
DROP TABLE orgs;
