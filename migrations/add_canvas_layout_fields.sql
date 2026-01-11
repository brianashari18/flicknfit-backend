-- Migration: Add canvas layout fields to saved_items_items table
-- Date: 2025-01-11
-- Description: Add support for manual outfit creation canvas layout preservation

-- Add canvas layout columns for outfit positioning
ALTER TABLE `saved_items_items` 
ADD COLUMN `position_x` DECIMAL(10,2) DEFAULT 0.00 COMMENT 'X coordinate on canvas' AFTER `quantity`,
ADD COLUMN `position_y` DECIMAL(10,2) DEFAULT 0.00 COMMENT 'Y coordinate on canvas' AFTER `position_x`,
ADD COLUMN `scale` DECIMAL(10,4) DEFAULT 1.0000 COMMENT 'Scale factor for item on canvas' AFTER `position_y`,
ADD COLUMN `rotation` DECIMAL(10,2) DEFAULT 0.00 COMMENT 'Rotation angle in degrees (0-360)' AFTER `scale`,
ADD COLUMN `z_index` INT DEFAULT 0 COMMENT 'Layer order for overlapping items (higher = on top)' AFTER `rotation`;

-- Add index for faster outfit lookups by z_index
CREATE INDEX `idx_saved_items_z_index` ON `saved_items_items`(`z_index`);