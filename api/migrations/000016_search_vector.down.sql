DROP INDEX IF EXISTS idx_assets_search_vector;
ALTER TABLE assets DROP COLUMN IF EXISTS search_vector;
