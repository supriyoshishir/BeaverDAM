-- Revert any 'scanning' assets to 'clean' before tightening the constraint.
UPDATE assets SET status = 'clean' WHERE status = 'scanning';
ALTER TABLE assets DROP CONSTRAINT assets_status_check;
ALTER TABLE assets ADD CONSTRAINT assets_status_check
    CHECK (status IN ('pending_upload','processing','clean','quarantined','archived'));
