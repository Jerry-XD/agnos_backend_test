-- +migrate Up
CREATE TABLE staffs (
    id          BIGSERIAL PRIMARY KEY,
    hospital_id BIGINT NOT NULL REFERENCES hospitals (id),
    username    TEXT NOT NULL,
    password    TEXT NOT NULL,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE NOT NULL,
    deleted_at  TIMESTAMP WITH TIME ZONE
);
-- Username is unique per hospital (same username may exist at another hospital).
CREATE UNIQUE INDEX idx_staffs_hospital_username ON staffs (hospital_id, username);
CREATE INDEX idx_staffs_hospital_id ON staffs (hospital_id);
CREATE INDEX idx_staffs_deleted_at ON staffs (deleted_at);

-- +migrate Down
DROP TABLE staffs;
