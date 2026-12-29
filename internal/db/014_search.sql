ALTER TABLE letters ADD COLUMN search_candidates jsonb;
ALTER TABLE ai_budget_ledger
    ADD COLUMN search_queries integer CHECK (search_queries >= 0),
    DROP CONSTRAINT ai_budget_ledger_purpose_shape_check,
    ADD CONSTRAINT ai_budget_ledger_purpose_shape_check
        CHECK ((purpose = 'reply' AND involved_user_id IS NOT NULL AND thread_id IS NOT NULL
                AND persona_id IS NOT NULL AND trigger_reason IN ('user_letter_reply','user_letter_reply_retry','work_search','work_commentary'))
            OR (purpose = 'world_tick' AND involved_user_id IS NULL AND thread_id IS NULL
                AND trigger_reason IN ('world_tick_regular','world_tick_catchup','world_tick_manual'))
            OR (purpose = 'admin_dry_run' AND involved_user_id IS NULL AND thread_id IS NULL
                AND persona_id IS NOT NULL AND trigger_reason = 'admin_dry_run'));

ALTER TABLE works_catalog DROP CONSTRAINT works_catalog_source_check,
    ADD CONSTRAINT works_catalog_source_check CHECK (source IN ('seed','tmdb','books','itunes','web','ai'));

ALTER TABLE persona_events ADD COLUMN review text
    CHECK (review IS NULL OR (kind='watched' AND char_length(review) BETWEEN 1 AND 120));
