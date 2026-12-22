-- 330: answer-quality checks for scheduled account tests.
-- quality_check plans ask generated questions with known answers instead of "hi";
-- the result keeps the score and the reasoning tokens the upstream reported.
ALTER TABLE scheduled_test_plans ADD COLUMN IF NOT EXISTS quality_check BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS quality_correct INT;
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS quality_total INT;
ALTER TABLE scheduled_test_results ADD COLUMN IF NOT EXISTS reasoning_tokens INT;
