-- +migrate Up
CREATE TABLE hospitals (
    id         BIGSERIAL PRIMARY KEY,
    code       TEXT NOT NULL,
    name       TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE
);
CREATE UNIQUE INDEX idx_hospitals_code ON hospitals (code);
CREATE INDEX idx_hospitals_deleted_at ON hospitals (deleted_at);

-- +migrate Down
DROP TABLE hospitals;
