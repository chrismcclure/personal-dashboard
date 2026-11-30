CREATE TABLE widgets (
    id uuid PRIMARY KEY,
    type text NOT NULL,
    title text NOT NULL,
    data jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX widgets_updated_at_idx ON widgets (updated_at DESC, id);
