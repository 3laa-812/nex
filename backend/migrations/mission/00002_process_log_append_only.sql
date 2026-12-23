-- +goose Up
-- The process log is append-only by rule (05-domain-rules §6): entries can
-- never be edited or deleted. The trigger enforces it in the database so no
-- code path can work around the rule, the same way the evidence trigger does.
-- +goose StatementBegin
CREATE FUNCTION mission.process_log_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'mission.process_log is append-only';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER process_log_no_update
  BEFORE UPDATE ON mission.process_log
  FOR EACH ROW EXECUTE FUNCTION mission.process_log_append_only();

CREATE TRIGGER process_log_no_delete
  BEFORE DELETE ON mission.process_log
  FOR EACH ROW EXECUTE FUNCTION mission.process_log_append_only();

-- +goose Down
DROP TRIGGER IF EXISTS process_log_no_delete ON mission.process_log;
DROP TRIGGER IF EXISTS process_log_no_update ON mission.process_log;
DROP FUNCTION IF EXISTS mission.process_log_append_only();