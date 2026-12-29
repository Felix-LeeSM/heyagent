ALTER TABLE letters ADD CONSTRAINT letters_id_thread_id_key UNIQUE (id, thread_id);

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT conname FROM pg_constraint
        WHERE conrelid = 'letter_notes'::regclass
          AND ((contype = 'c' AND pg_get_constraintdef(oid) LIKE '%kind%')
               OR (contype = 'f' AND confrelid = 'letters'::regclass))
    LOOP EXECUTE format('ALTER TABLE letter_notes DROP CONSTRAINT %I', r.conname); END LOOP;
END $$;

ALTER TABLE letter_notes
    ALTER COLUMN thread_id DROP NOT NULL, ALTER COLUMN letter_id DROP NOT NULL,
    ALTER COLUMN paragraph_index DROP NOT NULL, ALTER COLUMN sentence_index DROP NOT NULL,
    DROP COLUMN sender,
    ADD COLUMN owner_user_id bigint REFERENCES users,
    ADD COLUMN language text CHECK (language IS NULL OR language IN ('ja','en')),
    ADD COLUMN example_sentence text,
    ADD CONSTRAINT letter_notes_kind_check CHECK (kind IN ('correction','nuance','vocab')),
    ADD COLUMN sender text GENERATED ALWAYS AS (
        CASE kind WHEN 'correction' THEN 'user' WHEN 'nuance' THEN 'persona' ELSE NULL END
    ) STORED,
    ADD CONSTRAINT letter_notes_shape_check CHECK (
        (kind IN ('correction','nuance') AND thread_id IS NOT NULL AND letter_id IS NOT NULL
            AND paragraph_index IS NOT NULL AND paragraph_index > 0 AND sentence_index IS NOT NULL AND sentence_index > 0)
        OR (kind = 'vocab' AND owner_user_id IS NOT NULL AND (
            (thread_id IS NOT NULL AND letter_id IS NOT NULL AND paragraph_index IS NOT NULL AND paragraph_index > 0 AND sentence_index IS NOT NULL AND sentence_index > 0)
            OR (thread_id IS NULL AND letter_id IS NULL AND paragraph_index IS NULL AND sentence_index IS NULL AND language IS NOT NULL AND language IN ('ja','en'))
        ))
    ),
    ADD CONSTRAINT letter_notes_letter_sender_fkey FOREIGN KEY (letter_id, thread_id, sender) REFERENCES letters(id, thread_id, sender),
    ADD CONSTRAINT letter_notes_letter_thread_fkey FOREIGN KEY (letter_id, thread_id) REFERENCES letters(id, thread_id),
    ADD CONSTRAINT letter_notes_owner_thread_fkey FOREIGN KEY (thread_id, owner_user_id) REFERENCES threads(id, user_id);

CREATE UNIQUE INDEX letter_notes_vocab_unique ON letter_notes(thread_id, letter_id, paragraph_index, sentence_index, original_text) WHERE kind = 'vocab' AND thread_id IS NOT NULL;
CREATE UNIQUE INDEX letter_notes_standalone_vocab_unique ON letter_notes(owner_user_id, language, original_text) WHERE kind = 'vocab' AND thread_id IS NULL;

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT conname FROM pg_constraint WHERE conrelid = 'saved_notes'::regclass AND contype = 'f' AND confrelid = 'letter_notes'::regclass
    LOOP EXECUTE format('ALTER TABLE saved_notes DROP CONSTRAINT %I', r.conname); END LOOP;
END $$;

ALTER TABLE saved_notes
    ALTER COLUMN thread_id DROP NOT NULL,
    ADD CONSTRAINT saved_notes_letter_note_thread_fkey FOREIGN KEY (letter_note_id, thread_id) REFERENCES letter_notes(id, thread_id) ON DELETE CASCADE,
    ADD CONSTRAINT saved_notes_note_fkey FOREIGN KEY (letter_note_id) REFERENCES letter_notes(id) ON DELETE CASCADE;

CREATE FUNCTION check_saved_note_owner() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE note_thread bigint; note_owner bigint;
BEGIN
    SELECT thread_id, owner_user_id INTO note_thread, note_owner FROM letter_notes WHERE id = NEW.letter_note_id;
    IF NOT FOUND OR note_thread IS DISTINCT FROM NEW.thread_id OR (note_thread IS NULL AND note_owner IS DISTINCT FROM NEW.user_id) THEN
        RAISE EXCEPTION 'saved note ownership violation' USING ERRCODE = '23503';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER saved_note_owner BEFORE INSERT OR UPDATE ON saved_notes FOR EACH ROW EXECUTE FUNCTION check_saved_note_owner();

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT conname FROM pg_constraint
        WHERE conrelid = 'ai_budget_ledger'::regclass
          AND (conname IN ('ai_budget_ledger_purpose_check', 'ai_budget_ledger_purpose_shape_check') OR (contype = 'f' AND confrelid = 'reply_jobs'::regclass))
    LOOP EXECUTE format('ALTER TABLE ai_budget_ledger DROP CONSTRAINT %I', r.conname); END LOOP;
END $$;

ALTER TABLE ai_budget_ledger
    ADD COLUMN reply_job_ref bigint GENERATED ALWAYS AS (CASE WHEN purpose = 'reply' THEN ref_id ELSE NULL END) STORED,
    ADD CONSTRAINT ai_budget_ledger_reply_job_fkey FOREIGN KEY (reply_job_ref, thread_id) REFERENCES reply_jobs(id, thread_id),
    ADD CONSTRAINT ai_budget_ledger_purpose_check CHECK (purpose IN ('reply','world_tick','admin_dry_run','note_explain')),
    ADD CONSTRAINT ai_budget_ledger_purpose_shape_check CHECK (
        (purpose = 'reply' AND involved_user_id IS NOT NULL AND thread_id IS NOT NULL AND persona_id IS NOT NULL AND trigger_reason IN ('user_letter_reply','user_letter_reply_retry','work_search','work_commentary'))
        OR (purpose = 'world_tick' AND involved_user_id IS NULL AND thread_id IS NULL AND trigger_reason IN ('world_tick_regular','world_tick_catchup','world_tick_manual'))
        OR (purpose = 'admin_dry_run' AND involved_user_id IS NULL AND thread_id IS NULL AND persona_id IS NOT NULL AND trigger_reason = 'admin_dry_run')
        OR (purpose = 'note_explain' AND involved_user_id IS NOT NULL AND (thread_id IS NULL) = (persona_id IS NULL) AND trigger_reason = 'note_explain')
    );
