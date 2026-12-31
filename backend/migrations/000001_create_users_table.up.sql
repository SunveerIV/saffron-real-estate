CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    email TEXT UNIQUE NOT NULL,
    time_created TIMESTAMPTZ NOT NULL DEFAULT now()
);
