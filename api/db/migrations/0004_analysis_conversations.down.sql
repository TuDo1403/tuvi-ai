ALTER TABLE analysis_runs DROP COLUMN IF EXISTS assistant_message_id;
ALTER TABLE analysis_runs DROP COLUMN IF EXISTS conversation_id;
DROP TABLE IF EXISTS analysis_messages;
DROP TABLE IF EXISTS analysis_conversations;
