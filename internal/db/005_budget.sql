CREATE TABLE app_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    monthly_limit_micros bigint NOT NULL DEFAULT 0 CHECK (monthly_limit_micros >= 0),
    allowed_models text[] NOT NULL DEFAULT '{}', ai_calls_paused boolean NOT NULL DEFAULT true,
    world_scheduler_state text NOT NULL DEFAULT 'awaiting_first_login'
        CHECK (world_scheduler_state IN ('awaiting_first_login','active','paused_idle')),
    last_user_active_at timestamptz
);
INSERT INTO app_settings DEFAULT VALUES;

CREATE TABLE ai_budget_ledger (
    call_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    purpose text NOT NULL CHECK (purpose IN ('reply','world_tick')),
    trigger_reason text NOT NULL, trigger_meta jsonb NOT NULL DEFAULT '{}',
    persona_id text, involved_user_id bigint REFERENCES users, thread_id bigint,
    ref_id bigint NOT NULL, attempt_no integer NOT NULL CHECK (attempt_no > 0),
    model text NOT NULL, tier text NOT NULL,
    reserved_micros bigint NOT NULL CHECK (reserved_micros >= 0),
    settled_micros bigint CHECK (settled_micros >= 0),
    input_tokens bigint CHECK (input_tokens >= 0), output_tokens bigint CHECK (output_tokens >= 0),
    thinking_tokens bigint CHECK (thinking_tokens >= 0),
    status text NOT NULL DEFAULT 'reserved' CHECK (status IN ('reserved','settled','released','failed')),
    error_code text, started_at timestamptz NOT NULL DEFAULT now(), finished_at timestamptz,
    latency_ms bigint CHECK (latency_ms >= 0),
    CHECK ((purpose = 'reply' AND involved_user_id IS NOT NULL AND thread_id IS NOT NULL
            AND persona_id IS NOT NULL AND trigger_reason IN ('user_letter_reply','user_letter_reply_retry'))
        OR (purpose = 'world_tick' AND involved_user_id IS NULL AND thread_id IS NULL
            AND trigger_reason IN ('world_tick_regular','world_tick_catchup','world_tick_manual'))),
    FOREIGN KEY (thread_id, involved_user_id, persona_id) REFERENCES threads(id, user_id, persona_id),
    FOREIGN KEY (ref_id, thread_id) REFERENCES reply_jobs(id, thread_id),
    CHECK ((status = 'settled') = (settled_micros IS NOT NULL))
);
CREATE INDEX budget_month ON ai_budget_ledger(started_at);
