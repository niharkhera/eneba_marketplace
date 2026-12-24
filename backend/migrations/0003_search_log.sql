-- 0003_search_log: records each search term so we can rank "trending" searches
-- with a time-decayed score (ADR-0018). Terms are stored normalized (lower, trimmed).
CREATE TABLE IF NOT EXISTS search_log (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    term        text NOT NULL,
    searched_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_search_log_recent ON search_log (searched_at);
CREATE INDEX IF NOT EXISTS idx_search_log_term ON search_log (term);

-- Starter data so the trending dropdown is populated before real traffic arrives.
-- (term, days_ago) pairs; recency drives the decayed score.
INSERT INTO search_log (term, searched_at)
SELECT t, now() - (a || ' days')::interval
FROM (VALUES
    ('elden ring', 0), ('elden ring', 1), ('elden ring', 3), ('elden ring', 8),
    ('cyberpunk 2077', 0), ('cyberpunk 2077', 2), ('cyberpunk 2077', 2),
    ('hades', 0), ('hades', 1), ('hades', 1), ('hades', 4), ('hades', 5),
    ('baldurs gate 3', 0), ('baldurs gate 3', 1), ('baldurs gate 3', 6),
    ('god of war', 1), ('god of war', 3),
    ('stardew valley', 0), ('stardew valley', 10),
    ('gta v', 2), ('gta v', 12),
    ('ea sports fc 24', 6), ('ea sports fc 24', 6)
) AS s(t, a);
