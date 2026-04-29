CREATE TABLE IF NOT EXISTS feedback (
    id bigserial PRIMARY KEY,
    name text NOT NULL,
    email text NOT NULL,
    subject text NOT NULL,
    message text NOT NULL
);