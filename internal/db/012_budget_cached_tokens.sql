ALTER TABLE ai_budget_ledger
    ADD COLUMN cached_tokens bigint CHECK (cached_tokens >= 0),
    ADD CHECK (cached_tokens IS NULL OR input_tokens IS NULL OR cached_tokens <= input_tokens);
