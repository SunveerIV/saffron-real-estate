CREATE TABLE house_buy_requests (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id),
    first_name TEXT NOT NULL CHECK (length(trim(first_name)) <= 20),
    last_name TEXT NOT NULL CHECK (length(trim(last_name)) <= 20),
    address TEXT NOT NULL CHECK (length(trim(address)) <= 200),
    time_received TIMESTAMPTZ DEFAULT now(),
    price_offered_cents BIGINT NOT NULL CHECK (price_offered_cents >= 0),
    comments TEXT CHECK (LENGTH(comments) <= 200),

    CONSTRAINT first_name_not_empty CHECK (length(trim(first_name)) > 0),
    CONSTRAINT last_name_not_empty CHECK (length(trim(last_name)) > 0),
    CONSTRAINT address_not_empty CHECK (length(trim(address)) > 0)
);
