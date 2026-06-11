-- Add a stored generated tsvector for full-text search on assets.
-- Weights: A = filename/original_filename, B = metadata JSON, C = ai_tags JSON.
-- The generated column is automatically maintained by Postgres on every write.
ALTER TABLE assets ADD COLUMN IF NOT EXISTS search_vector tsvector
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english'::regconfig, coalesce(filename, '')), 'A') ||
        setweight(to_tsvector('english'::regconfig, coalesce(original_filename, '')), 'A') ||
        setweight(to_tsvector('english'::regconfig, coalesce(metadata::text, '{}')), 'B') ||
        setweight(to_tsvector('english'::regconfig, coalesce(ai_tags::text, '[]')), 'C')
    ) STORED;

CREATE INDEX IF NOT EXISTS idx_assets_search_vector ON assets USING GIN(search_vector);
