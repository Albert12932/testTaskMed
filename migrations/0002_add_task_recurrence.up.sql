ALTER TABLE tasks DROP COLUMN IF EXISTS recurrence;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_rule TEXT;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_dates TEXT[];

ALTER TABLE tasks ADD CONSTRAINT recurrence_dates_format
    CHECK (
        recurrence_dates IS NULL OR
        recurrence_dates::DATE[] IS NOT NULL
    );
