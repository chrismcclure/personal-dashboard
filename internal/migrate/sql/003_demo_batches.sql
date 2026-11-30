-- Implements: DATA-008, DATA-009
-- Spec: docs/specs/architecture.md
-- One row records that a named demo batch has already been decided.
CREATE TABLE demo_batches (
    name text PRIMARY KEY,
    seeded boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
