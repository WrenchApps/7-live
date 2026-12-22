CREATE TABLE IF NOT EXISTS profiles (
    account_id bigint PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    name varchar(120) NOT NULL CHECK (length(trim(name)) > 0),
    birth_date date,
    church varchar(120) NOT NULL DEFAULT '',
    district varchar(120) NOT NULL DEFAULT '',
    goals text[] NOT NULL DEFAULT '{}',
    reminders boolean NOT NULL DEFAULT false
);
