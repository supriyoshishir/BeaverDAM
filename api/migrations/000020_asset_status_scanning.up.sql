-- Add 'scanning' status: the asset has been processed (thumbnails/metadata) but
-- is awaiting an asynchronous malware verdict from Microsoft Defender for Storage.
ALTER TABLE assets DROP CONSTRAINT assets_status_check;
ALTER TABLE assets ADD CONSTRAINT assets_status_check
    CHECK (status IN ('pending_upload','processing','scanning','clean','quarantined','archived'));
