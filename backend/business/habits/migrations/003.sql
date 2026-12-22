CREATE TABLE IF NOT EXISTS habits (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    name varchar(100) NOT NULL,
    pillar text NOT NULL,
    unit text NOT NULL,
    archived_from date
);
CREATE INDEX IF NOT EXISTS habits_owner ON habits(account_id);
CREATE TABLE IF NOT EXISTS habit_targets (
    habit_id bigint NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    starts_on date NOT NULL,
    target integer NOT NULL CHECK (target > 0),
    PRIMARY KEY(habit_id, starts_on)
);
CREATE TABLE IF NOT EXISTS habit_totals (
    habit_id bigint NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    recorded_on date NOT NULL,
    total integer NOT NULL CHECK (total >= 0),
    PRIMARY KEY(habit_id, recorded_on)
);
