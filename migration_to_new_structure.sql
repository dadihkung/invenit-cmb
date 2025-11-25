-- Migration Script: Transform InvenIT to New Consolidated Structure
-- Run this script to migrate from old assignment-based structure to new integrated structure

USE invenIT;

-- Step 1: Create divisions table
CREATE TABLE IF NOT EXISTS `divisions` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `code` varchar(50) NOT NULL,
  `name` varchar(100) NOT NULL,
  `branch_id` int(11) DEFAULT NULL,
  `created_by` varchar(100) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT current_timestamp(),
  `updated_by` varchar(100) DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`),
  KEY `branch_id` (`branch_id`),
  CONSTRAINT `divisions_ibfk_1` FOREIGN KEY (`branch_id`) REFERENCES `branches` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Step 2: Create inventory_logs table
CREATE TABLE IF NOT EXISTS `inventory_logs` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `inventory_id` int(11) NOT NULL,
  `event_type` enum('CREATED','ASSIGNMENT','STATUS_CHANGE','MAINTENANCE','DISPOSAL','RETURN') NOT NULL,
  `detail_notes` text DEFAULT NULL,
  `effective_date` timestamp NULL DEFAULT current_timestamp(),
  `related_user` varchar(100) DEFAULT NULL,
  `related_branch_id` int(11) DEFAULT NULL,
  `related_division_id` int(11) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `inventory_id` (`inventory_id`),
  KEY `related_branch_id` (`related_branch_id`),
  KEY `related_division_id` (`related_division_id`),
  CONSTRAINT `inventory_logs_ibfk_1` FOREIGN KEY (`inventory_id`) REFERENCES `inventory_items` (`id`) ON DELETE CASCADE,
  CONSTRAINT `inventory_logs_ibfk_2` FOREIGN KEY (`related_branch_id`) REFERENCES `branches` (`id`),
  CONSTRAINT `inventory_logs_ibfk_3` FOREIGN KEY (`related_division_id`) REFERENCES `divisions` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Step 3: Add new columns to inventory_items table
ALTER TABLE `inventory_items` 
ADD COLUMN `division_id` int(11) DEFAULT NULL AFTER `custom_specs_json`,
ADD COLUMN `branch_id` int(11) DEFAULT NULL AFTER `division_id`,
ADD COLUMN `assigned_to` varchar(100) DEFAULT NULL AFTER `branch_id`,
ADD COLUMN `assigned_date` date DEFAULT NULL AFTER `assigned_to`,
ADD COLUMN `return_date` date DEFAULT NULL AFTER `assigned_date`,
ADD COLUMN `assignment_notes` text DEFAULT NULL AFTER `return_date`;

-- Step 4: Modify status column to use new ENUM values
ALTER TABLE `inventory_items` 
MODIFY COLUMN `status` enum('PLANNING','ACQUITING','USING','MAINTAINING','DISPOSING') NOT NULL DEFAULT 'PLANNING';

-- Step 5: Add foreign key constraints for new columns
ALTER TABLE `inventory_items`
ADD CONSTRAINT `inventory_items_division_fk` FOREIGN KEY (`division_id`) REFERENCES `divisions` (`id`),
ADD CONSTRAINT `inventory_items_branch_fk` FOREIGN KEY (`branch_id`) REFERENCES `branches` (`id`);

-- Step 6: Insert sample divisions
INSERT IGNORE INTO `divisions` (`code`, `name`, `branch_id`, `created_by`) VALUES
('IT', 'Information Technology', 4, 'system'),
('HR', 'Human Resources', 4, 'system'),
('FIN', 'Finance', 4, 'system'),
('OPS', 'Operations', 4, 'system'),
('MKT', 'Marketing', 5, 'system');

-- Step 7: Migrate assignment data (if inventory_assignments table exists)
UPDATE inventory_items ii
JOIN (
    SELECT 
        ia.inventory_id,
        ia.branch_id,
        ia.assigned_to,
        ia.assigned_date,
        ia.return_date,
        ia.notes as assignment_notes,
        CASE ia.status
            WHEN 'available' THEN 'PLANNING'
            WHEN 'in-use' THEN 'USING'
            WHEN 'maintenance' THEN 'MAINTAINING'
            WHEN 'disposed' THEN 'DISPOSING'
            ELSE 'PLANNING'
        END AS new_status
    FROM inventory_assignments ia
    INNER JOIN (
        SELECT inventory_id, MAX(id) AS max_id
        FROM inventory_assignments
        GROUP BY inventory_id
    ) latest ON ia.id = latest.max_id
) latest_assignment ON ii.id = latest_assignment.inventory_id
SET
    ii.branch_id = latest_assignment.branch_id,
    ii.assigned_to = latest_assignment.assigned_to,
    ii.assigned_date = latest_assignment.assigned_date,
    ii.return_date = latest_assignment.return_date,
    ii.assignment_notes = latest_assignment.assignment_notes,
    ii.status = latest_assignment.new_status
WHERE EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'invenIT' AND table_name = 'inventory_assignments');

-- Step 8: Create initial logs for existing items
INSERT INTO inventory_logs (inventory_id, event_type, detail_notes, effective_date, related_user)
SELECT id, 'CREATED', CONCAT('Item created: ', name), created_at, created_by
FROM inventory_items
WHERE created_at IS NOT NULL;

-- Step 9: Drop old inventory_assignments table (if exists)
DROP TABLE IF EXISTS `inventory_assignments`;

-- Step 10: Update any remaining NULL status values
UPDATE inventory_items SET status = 'PLANNING' WHERE status IS NULL;

COMMIT;