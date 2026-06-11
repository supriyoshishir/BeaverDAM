UPDATE assets SET status = 'processing' WHERE status = 'pending_upload';
ALTER TABLE assets DROP CONSTRAINT assets_status_check;
ALTER TABLE assets ADD CONSTRAINT assets_status_check
    CHECK (status IN ('processing','clean','quarantined','archived'));
