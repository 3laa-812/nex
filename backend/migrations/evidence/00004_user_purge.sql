-- +goose Up
-- Account purge is the only path that may remove a student's ledger rows or
-- clear a deleted reviewer id. The purge consumer sets the transaction-local
-- nex.purge_user before it calls the purge queries. All other mutations stay
-- blocked by the append-only trigger.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION evidence.deny_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  purge_user text := current_setting('nex.purge_user', true);
BEGIN
  IF TG_OP = 'DELETE' AND purge_user IS NOT NULL
     AND OLD.student_id::text = purge_user THEN
    RETURN OLD;
  END IF;
  IF TG_OP = 'UPDATE' AND purge_user IS NOT NULL
     AND OLD.reviewer_id::text = purge_user
     AND NEW.reviewer_id IS NULL
     AND NEW.id = OLD.id
     AND NEW.student_id = OLD.student_id
     AND NEW.skill_id = OLD.skill_id
     AND NEW.kind = OLD.kind
     AND NEW.review_id IS NOT DISTINCT FROM OLD.review_id
     AND NEW.submission_id IS NOT DISTINCT FROM OLD.submission_id
     AND NEW.level = OLD.level
     AND NEW.occurred_at = OLD.occurred_at
     AND NEW.content_hash = OLD.content_hash
     AND NEW.supersedes_id IS NOT DISTINCT FROM OLD.supersedes_id
     AND NEW.created_at = OLD.created_at THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'evidence.evidence_items is append-only';
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only policy: the trigger stays in place.
SELECT 1;
