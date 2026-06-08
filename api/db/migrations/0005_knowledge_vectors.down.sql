DROP INDEX IF EXISTS knowledge_chunks_embedding_hnsw_idx;
DROP INDEX IF EXISTS knowledge_chunks_embedding_model_idx;
DROP INDEX IF EXISTS knowledge_chunks_metadata_gin_idx;
DROP INDEX IF EXISTS knowledge_chunks_source_path_idx;
DROP INDEX IF EXISTS knowledge_documents_source_path_idx;
DROP TABLE IF EXISTS knowledge_chunks;
DROP TABLE IF EXISTS knowledge_documents;
