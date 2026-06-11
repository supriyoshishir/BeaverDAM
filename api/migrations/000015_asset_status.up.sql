-- Add 'pending_upload' as a valid asset status for the two-step upload flow.
ALTER TABLE assets DROP CONSTRAINT assets_status_check;
ALTER TABLE assets ADD CONSTRAINT assets_status_check
    CHECK (status IN ('pending_upload','processing','clean','quarantined','archived'));
