-- +goose Up
-- Account purge may delete process-log entries written by the deleted user,
-- or entries attached to that user's individual submission. The purge
-- consumer sets the transaction-local nex.purge_user before it calls the
-- purge queries. Every other update or delete stays blocked.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION mission.process_log_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  purge_user text := current_setting('nex.purge_user', true);
BEGIN
  IF TG_OP = 'DELETE' AND purge_user IS NOT NULL
     AND (
       OLD.author_id::text = purge_user
       OR EXISTS (
         SELECT 1 FROM mission.submissions s
         WHERE s.id = OLD.submission_id
           AND s.submitted_by::text = purge_user
           AND s.team_id IS NULL
       )
     ) THEN
    RETURN OLD;
  END IF;
  RAISE EXCEPTION 'mission.process_log is append-only';
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only policy: the trigger stays in place.
SELECT 1;
