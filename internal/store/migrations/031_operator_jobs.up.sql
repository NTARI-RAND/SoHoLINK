-- 031_operator_jobs.up.sql
-- A job may be submitted by an OPERATOR (a frontend such as Cloudy) for one of
-- its own operator-registered nodes (migration 030), instead of by a
-- PARTICIPANT. Under Cloudy decisions 0002 and 0003 the coordinator holds no
-- member money: the buyer pays the producer through the frontend, so an
-- operator job carries no participant, no Stripe charge, and no metering row.
--
-- Exactly one submitter, as migration 030 does for node owners. Every existing
-- job has participant_id (SubmitJob requires a consumer, and participants
-- cannot be deleted while jobs reference them), so the check validates; if a
-- row ever violated it, this migration fails loudly rather than skipping it.
-- Operator jobs set operator_id and leave participant_id NULL. The job's node
-- must belong to the same operator; that is checked in the submitting
-- transaction.
ALTER TABLE jobs
    ADD COLUMN operator_id TEXT REFERENCES operators(id) ON DELETE RESTRICT;

ALTER TABLE jobs
    ADD CONSTRAINT jobs_one_submitter CHECK ((participant_id IS NULL) <> (operator_id IS NULL));

CREATE INDEX idx_jobs_operator_id ON jobs (operator_id) WHERE operator_id IS NOT NULL;
