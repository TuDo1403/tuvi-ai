CREATE TABLE IF NOT EXISTS analysis_conversations (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT '',
    chart_id TEXT NOT NULL,
    entity_addr TEXT NOT NULL DEFAULT 'chart',
    target TEXT NOT NULL DEFAULT 'chart',
    title TEXT NOT NULL DEFAULT '',
    subtitle TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active',
    next_message_seq BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE analysis_conversations ADD COLUMN IF NOT EXISTS user_id TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS analysis_messages (
    id TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL REFERENCES analysis_conversations(id) ON DELETE CASCADE,
    run_id TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    markdown TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'final',
    seq BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (conversation_id, seq)
);

ALTER TABLE analysis_runs ADD COLUMN IF NOT EXISTS conversation_id TEXT NOT NULL DEFAULT '';
ALTER TABLE analysis_runs ADD COLUMN IF NOT EXISTS assistant_message_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS analysis_conversations_chart_updated_idx ON analysis_conversations (chart_id, updated_at DESC, id);
CREATE INDEX IF NOT EXISTS analysis_conversations_chart_status_updated_idx ON analysis_conversations (chart_id, status, updated_at DESC, id);
CREATE INDEX IF NOT EXISTS analysis_conversations_user_updated_idx ON analysis_conversations (user_id, updated_at DESC, id);
CREATE INDEX IF NOT EXISTS analysis_conversations_user_chart_updated_idx ON analysis_conversations (user_id, chart_id, updated_at DESC, id);
CREATE INDEX IF NOT EXISTS analysis_messages_conversation_seq_idx ON analysis_messages (conversation_id, seq);
CREATE INDEX IF NOT EXISTS analysis_messages_run_idx ON analysis_messages (run_id) WHERE run_id <> '';
CREATE INDEX IF NOT EXISTS analysis_runs_conversation_idx ON analysis_runs (conversation_id) WHERE conversation_id <> '';
CREATE INDEX IF NOT EXISTS analysis_runs_assistant_message_idx ON analysis_runs (assistant_message_id) WHERE assistant_message_id <> '';
