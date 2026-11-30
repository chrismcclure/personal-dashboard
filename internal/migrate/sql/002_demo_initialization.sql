-- Implements: DATA-007, DATA-008
-- Spec: docs/specs/architecture.md
-- One row records that demo initialization has already been decided.
CREATE TABLE demo_initialization (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    seeded boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
