DROP TABLE IF EXISTS vehicle_listing_events CASCADE;
DROP FUNCTION IF EXISTS vehicle_listing_append_only();
ALTER TABLE vehicles DROP COLUMN IF EXISTS listing_status;
