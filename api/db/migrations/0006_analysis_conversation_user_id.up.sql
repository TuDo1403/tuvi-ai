ALTER TABLE analysis_conversations ADD COLUMN IF NOT EXISTS user_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS analysis_conversations_user_updated_idx ON analysis_conversations (user_id, updated_at DESC, id);
CREATE INDEX IF NOT EXISTS analysis_conversations_user_chart_updated_idx ON analysis_conversations (user_id, chart_id, updated_at DESC, id);
