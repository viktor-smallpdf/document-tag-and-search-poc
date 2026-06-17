-- Enable the pgvector extension so the database can store and query
-- vector embeddings used for document search.
CREATE EXTENSION IF NOT EXISTS vector;
