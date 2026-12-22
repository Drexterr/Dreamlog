-- Which post or place a signup came from (the link's utm_source). NULL = unknown.
ALTER TABLE launch_waitlist
    ADD COLUMN source TEXT CHECK (source ~ '^[a-z0-9][a-z0-9_-]{0,63}$');
