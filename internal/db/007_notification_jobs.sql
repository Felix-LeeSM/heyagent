ALTER TABLE notifications
    ADD COLUMN reply_job_id bigint,
    ADD FOREIGN KEY (reply_job_id, thread_id) REFERENCES reply_jobs(id, thread_id),
    ADD UNIQUE (reply_job_id, kind);
