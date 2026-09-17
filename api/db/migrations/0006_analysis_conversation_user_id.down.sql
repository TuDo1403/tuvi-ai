DROP INDEX IF EXISTS analysis_conversations_user_chart_updated_idx;
DROP INDEX IF EXISTS analysis_conversations_user_updated_idx;
ALTER TABLE analysis_conversations DROP COLUMN IF EXISTS user_id;
