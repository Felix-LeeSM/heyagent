ALTER TABLE letters
    ADD COLUMN topic_summary text CHECK (topic_summary IS NULL OR btrim(topic_summary) <> ''),
    ADD COLUMN keywords text[] NOT NULL DEFAULT '{}';

CREATE INDEX letters_keywords_gin ON letters USING gin (keywords);
CREATE INDEX letters_thread_delivered_idx ON letters (thread_id, delivered_at DESC, seq DESC) WHERE delivered_at IS NOT NULL;
