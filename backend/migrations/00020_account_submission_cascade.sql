-- +goose Up
ALTER TABLE submissions DROP CONSTRAINT submissions_user_id_fkey,
    ADD CONSTRAINT submissions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;
ALTER TABLE submission_requests DROP CONSTRAINT submission_requests_user_id_fkey,
    ADD CONSTRAINT submission_requests_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;
ALTER TABLE user_task_scores DROP CONSTRAINT user_task_scores_user_id_fkey,
    ADD CONSTRAINT user_task_scores_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE user_task_scores DROP CONSTRAINT user_task_scores_user_id_fkey,
    ADD CONSTRAINT user_task_scores_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id);
ALTER TABLE submission_requests DROP CONSTRAINT submission_requests_user_id_fkey,
    ADD CONSTRAINT submission_requests_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id);
ALTER TABLE submissions DROP CONSTRAINT submissions_user_id_fkey,
    ADD CONSTRAINT submissions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id);
