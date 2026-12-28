ALTER TABLE persona_world_state
    ADD COLUMN season_digests jsonb NOT NULL DEFAULT '[]'::jsonb
    CHECK (jsonb_typeof(season_digests) = 'array');

ALTER TABLE persona_episodes
    ADD COLUMN milestone_note text,
    ADD COLUMN keywords text[] NOT NULL DEFAULT '{}';

CREATE INDEX persona_episodes_keywords_gin ON persona_episodes USING gin (keywords);
