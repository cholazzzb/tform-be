-- +migrate Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- +migrate Up
CREATE TABLE forms (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL,  -- from supabase.auth.users.id
    title         TEXT NOT NULL,
    description   TEXT,
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- +migrate Up
CREATE TABLE form_fields (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    form_id       UUID REFERENCES forms(id) ON DELETE CASCADE,
    label         TEXT NOT NULL,
    field_type    TEXT NOT NULL,  -- e.g., "text", "multiple_choice", "checkbox"
    required      BOOLEAN DEFAULT false,
    options       JSONB,          -- for multiple choice/checkbox values
    position      INT NOT NULL
);

-- +migrate Up
CREATE TABLE responses (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    form_id       UUID REFERENCES forms(id) ON DELETE CASCADE,
    submitted_at  TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 📌 answers (each field’s answer in a response)
CREATE TABLE answers (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    response_id   UUID REFERENCES responses(id) ON DELETE CASCADE,
    field_id      UUID REFERENCES form_fields(id) ON DELETE CASCADE,
    answer        TEXT,
    UNIQUE(response_id, field_id)
);
