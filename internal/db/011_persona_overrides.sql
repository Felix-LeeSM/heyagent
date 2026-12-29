CREATE TABLE persona_overrides (
    persona_id text PRIMARY KEY REFERENCES persona_world_state(persona_id) ON DELETE CASCADE,
    patch jsonb NOT NULL CHECK (jsonb_typeof(patch) = 'object'),
    updated_at timestamptz NOT NULL DEFAULT now()
);

DO $$
DECLARE
    r record;
BEGIN
    FOR r IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'ai_budget_ledger'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) LIKE '%world_tick%'
    LOOP
        EXECUTE format('ALTER TABLE ai_budget_ledger DROP CONSTRAINT %I', r.conname);
    END LOOP;
END $$;

ALTER TABLE ai_budget_ledger
    ADD CONSTRAINT ai_budget_ledger_purpose_check
        CHECK (purpose IN ('reply','world_tick','admin_dry_run')),
    ADD CONSTRAINT ai_budget_ledger_purpose_shape_check
        CHECK ((purpose = 'reply' AND involved_user_id IS NOT NULL AND thread_id IS NOT NULL
                AND persona_id IS NOT NULL AND trigger_reason IN ('user_letter_reply','user_letter_reply_retry'))
            OR (purpose = 'world_tick' AND involved_user_id IS NULL AND thread_id IS NULL
                AND trigger_reason IN ('world_tick_regular','world_tick_catchup','world_tick_manual'))
            OR (purpose = 'admin_dry_run' AND involved_user_id IS NULL AND thread_id IS NULL
                AND persona_id IS NOT NULL AND trigger_reason = 'admin_dry_run'));
