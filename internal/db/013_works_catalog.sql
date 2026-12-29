CREATE TABLE works_catalog (
    work_id text PRIMARY KEY,
    title text NOT NULL CHECK (btrim(title) <> ''),
    category text NOT NULL CHECK (category IN ('film', 'book', 'music', 'event')),
    summary text NOT NULL DEFAULT '',
    event_period text NOT NULL DEFAULT '',
    source text NOT NULL CHECK (source IN ('seed', 'tmdb', 'books', 'itunes', 'web')),
    fetched_at timestamptz NOT NULL DEFAULT now()
);
