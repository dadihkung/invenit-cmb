-- Fix asset_tag unique constraint issue
-- Allow NULL values for empty asset_tag to avoid duplicate empty string constraint violations

ALTER TABLE inventory_items MODIFY COLUMN asset_tag VARCHAR(255) NULL;

-- Update empty asset_tag values to NULL
UPDATE inventory_items SET asset_tag = NULL WHERE asset_tag = '';

-- Drop existing unique constraint if it exists
ALTER TABLE inventory_items DROP INDEX asset_tag;

-- Add new unique constraint that allows multiple NULL values
ALTER TABLE inventory_items ADD UNIQUE KEY unique_asset_tag (asset_tag);