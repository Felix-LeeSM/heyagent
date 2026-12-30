ALTER TABLE app_settings
    ADD COLUMN model_routes jsonb NOT NULL DEFAULT '{}'::jsonb
    CHECK (jsonb_typeof(model_routes) = 'object');
