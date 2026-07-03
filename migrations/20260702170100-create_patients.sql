-- +migrate Up
CREATE TABLE patients (
    id             BIGSERIAL PRIMARY KEY,
    hospital_id    BIGINT NOT NULL REFERENCES hospitals (id),
    first_name_th  TEXT,
    middle_name_th TEXT,
    last_name_th   TEXT,
    first_name_en  TEXT,
    middle_name_en TEXT,
    last_name_en   TEXT,
    date_of_birth  DATE,
    patient_hn     TEXT NOT NULL,
    national_id    VARCHAR(13),
    passport_id    TEXT,
    phone_number   TEXT,
    email          TEXT,
    gender         TEXT,
    created_at     TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE NOT NULL,
    deleted_at     TIMESTAMP WITH TIME ZONE,
    -- national_id, when present, must be exactly 13 digits (Thai national id).
    CONSTRAINT chk_patients_national_id CHECK (national_id = '' OR national_id ~ '^[0-9]{13}$'),
    -- gender, when present, must be M or F.
    CONSTRAINT chk_patients_gender CHECK (gender = '' OR gender IN ('M', 'F'))
);
-- A patient (by hospital number) is unique within a hospital; used for upserts.
CREATE UNIQUE INDEX idx_patients_hospital_hn ON patients (hospital_id, patient_hn);
CREATE INDEX idx_patients_hospital_id ON patients (hospital_id);
CREATE INDEX idx_patients_national_id ON patients (national_id);
CREATE INDEX idx_patients_passport_id ON patients (passport_id);
CREATE INDEX idx_patients_deleted_at ON patients (deleted_at);

-- +migrate Down
DROP TABLE patients;
