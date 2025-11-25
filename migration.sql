-- InvenIT Database Migration Script
-- Migrating from old structure to new consolidated structure

USE invenIT;

-- Step 1: Create divisions table if not exists
CREATE TABLE IF NOT EXISTS `divisions` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `code` varchar(50) NOT NULL,
  `name` varchar(100) NOT NULL,
  `branch_id` int(11) DEFAULT NULL COMMENT 'Optional: Link to the main branch',
  `created_by` varchar(50) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT current_timestamp(),
  `updated_by` varchar(50) DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `code` (`code`),
  KEY `branch_id` (`branch_id`),
  CONSTRAINT `divisions_ibfk_1` FOREIGN KEY (`branch_id`) REFERENCES `branches` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Step 2: Create inventory_logs table if not exists
CREATE TABLE IF NOT EXISTS `inventory_logs` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `inventory_id` int(11) NOT NULL,
  `event_type` varchar(50) NOT NULL COMMENT 'e.g., ASSIGNMENT, MAINTENANCE_START, DISPOSAL',
  `detail_notes` text DEFAULT NULL,
  `effective_date` datetime DEFAULT current_timestamp(),
  `related_user` varchar(150) DEFAULT NULL COMMENT 'User or person involved in the event',
  `related_branch_id` int(11) DEFAULT NULL COMMENT 'Branch ID associated with the log entry',
  `related_division_id` int(11) DEFAULT NULL COMMENT 'Division ID associated with the log entry',
  PRIMARY KEY (`id`),
  KEY `inventory_id` (`inventory_id`),
  KEY `related_branch_id` (`related_branch_id`),
  KEY `related_division_id` (`related_division_id`),
  CONSTRAINT `inventory_logs_ibfk_1` FOREIGN KEY (`inventory_id`) REFERENCES `inventory_items` (`id`),
  CONSTRAINT `inventory_logs_ibfk_2` FOREIGN KEY (`related_branch_id`) REFERENCES `branches` (`id`),
  CONSTRAINT `inventory_logs_ibfk_3` FOREIGN KEY (`related_division_id`) REFERENCES `divisions` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Step 3: Add new columns to inventory_items table
ALTER TABLE `inventory_items` 
ADD COLUMN IF NOT EXISTS `manufacturer` varchar(150) DEFAULT NULL COMMENT 'Hardware Brand or Software Publisher',
ADD COLUMN IF NOT EXISTS `model_version` varchar(100) DEFAULT NULL COMMENT 'Hardware Model or Software Version',
ADD COLUMN IF NOT EXISTS `asset_tag` varchar(50) DEFAULT NULL COMMENT 'Unique identifier for physical assets',
ADD COLUMN IF NOT EXISTS `room_or_sublocation` varchar(150) DEFAULT NULL COMMENT 'Specific physical spot within the branch/division',
ADD COLUMN IF NOT EXISTS `ram_memory` varchar(50) DEFAULT NULL COMMENT 'e.g., 16GB, only for hardware',
ADD COLUMN IF NOT EXISTS `storage_capacity` varchar(50) DEFAULT NULL COMMENT 'e.g., 512GB SSD, 1TB HDD',
ADD COLUMN IF NOT EXISTS `operating_system` varchar(100) DEFAULT NULL COMMENT 'e.g., Windows 11 Pro, macOS Ventura',
ADD COLUMN IF NOT EXISTS `processor_cpu` varchar(100) DEFAULT NULL COMMENT 'e.g., Intel Core i7-12700K',
ADD COLUMN IF NOT EXISTS `custom_specs_json` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL COMMENT 'Flexible field for any other unique hardware/software details' CHECK (json_valid(`custom_specs_json`)),
ADD COLUMN IF NOT EXISTS `division_id` int(11) DEFAULT NULL COMMENT 'Current Division ID where the item is assigned',
ADD COLUMN IF NOT EXISTS `branch_id` int(11) DEFAULT NULL COMMENT 'Current Branch ID where the item is assigned or located',
ADD COLUMN IF NOT EXISTS `assigned_to` varchar(150) DEFAULT NULL COMMENT 'The user/employee the item is currently assigned to',
ADD COLUMN IF NOT EXISTS `assigned_date` date DEFAULT NULL COMMENT 'The date the item was last assigned',
ADD COLUMN IF NOT EXISTS `return_date` date DEFAULT NULL COMMENT 'The expected/actual return date for the current assignment',
ADD COLUMN IF NOT EXISTS `assignment_notes` text DEFAULT NULL COMMENT 'Notes related to the current assignment or location';

-- Step 4: Update status column to new ENUM values
ALTER TABLE `inventory_items` 
MODIFY COLUMN `status` enum('PLANNING','ACQUITING','USING','MAINTAINING','DISPOSING') NOT NULL DEFAULT 'PLANNING' COMMENT 'Inventory Lifecycle Status';

-- Step 5: Add foreign key constraints for new columns
ALTER TABLE `inventory_items` 
ADD CONSTRAINT IF NOT EXISTS `inventory_items_ibfk_2` FOREIGN KEY (`branch_id`) REFERENCES `branches` (`id`),
ADD CONSTRAINT IF NOT EXISTS `inventory_items_ibfk_3` FOREIGN KEY (`division_id`) REFERENCES `divisions` (`id`);

-- Step 6: Add unique constraint for asset_tag
ALTER TABLE `inventory_items` 
ADD UNIQUE KEY IF NOT EXISTS `asset_tag` (`asset_tag`);

-- Step 7: Migrate data from inventory_assignments to inventory_items (if table exists)
UPDATE inventory_items i 
INNER JOIN (
    SELECT 
        inventory_id,
        branch_id,
        assigned_to,
        assigned_date,
        return_date,
        notes as assignment_notes,
        CASE 
            WHEN status = 'available' THEN 'PLANNING'
            WHEN status = 'in-use' THEN 'USING'
            WHEN status = 'maintenance' THEN 'MAINTAINING'
            WHEN status = 'disposed' THEN 'DISPOSING'
            ELSE 'PLANNING'
        END as new_status
    FROM inventory_assignments 
    WHERE id IN (
        SELECT MAX(id) FROM inventory_assignments GROUP BY inventory_id
    )
) latest_assignment ON i.id = latest_assignment.inventory_id
SET 
    i.branch_id = latest_assignment.branch_id,
    i.assigned_to = latest_assignment.assigned_to,
    i.assigned_date = latest_assignment.assigned_date,
    i.return_date = latest_assignment.return_date,
    i.assignment_notes = latest_assignment.assignment_notes,
    i.status = latest_assignment.new_status
WHERE EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'invenIT' AND table_name = 'inventory_assignments');

-- Step 8: Migrate assignment history to inventory_logs
INSERT INTO inventory_logs (inventory_id, event_type, detail_notes, effective_date, related_user, related_branch_id)
SELECT 
    inventory_id,
    CASE 
        WHEN status = 'available' THEN 'STATUS_CHANGE'
        WHEN status = 'in-use' THEN 'ASSIGNMENT'
        WHEN status = 'maintenance' THEN 'MAINTENANCE_START'
        WHEN status = 'disposed' THEN 'DISPOSAL'
        ELSE 'STATUS_CHANGE'
    END as event_type,
    CONCAT('Migrated from assignments: ', COALESCE(notes, 'No notes')) as detail_notes,
    COALESCE(assigned_date, created_at) as effective_date,
    assigned_to as related_user,
    branch_id as related_branch_id
FROM inventory_assignments 
WHERE EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'invenIT' AND table_name = 'inventory_assignments');

-- Step 9: Insert sample divisions data
INSERT IGNORE INTO divisions (code, name, branch_id, created_by) VALUES
('IT', 'Information Technology', 1, 'system'),
('HR', 'Human Resources', 1, 'system'),
('FIN', 'Finance', 1, 'system'),
('OPS', 'Operations', 1, 'system'),
('MKT', 'Marketing', 1, 'system');

-- Step 10: Drop old inventory_assignments table (uncomment when ready)
-- DROP TABLE IF EXISTS inventory_assignments;

-- Migration completed
SELECT 'Migration completed successfully' as status;