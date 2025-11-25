-- Database optimization queries for better performance
-- Run these to optimize the database structure and indexes

-- Add indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_inventory_status ON inventory_items(status);
CREATE INDEX IF NOT EXISTS idx_inventory_category ON inventory_items(category_id);
CREATE INDEX IF NOT EXISTS idx_inventory_branch ON inventory_items(branch_id);
CREATE INDEX IF NOT EXISTS idx_inventory_division ON inventory_items(division_id);
CREATE INDEX IF NOT EXISTS idx_inventory_updated ON inventory_items(updated_at);
CREATE INDEX IF NOT EXISTS idx_inventory_search ON inventory_items(name, description, serial_number);
CREATE INDEX IF NOT EXISTS idx_inventory_assigned ON inventory_items(assigned_to);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_inventory_status_category ON inventory_items(status, category_id);
CREATE INDEX IF NOT EXISTS idx_inventory_status_branch ON inventory_items(status, branch_id);
CREATE INDEX IF NOT EXISTS idx_inventory_category_branch ON inventory_items(category_id, branch_id);

-- Optimize inventory_logs table
CREATE INDEX IF NOT EXISTS idx_logs_inventory ON inventory_logs(inventory_id);
CREATE INDEX IF NOT EXISTS idx_logs_date ON inventory_logs(effective_date);
CREATE INDEX IF NOT EXISTS idx_logs_type ON inventory_logs(event_type);

-- Add covering index for stats queries
CREATE INDEX IF NOT EXISTS idx_inventory_stats ON inventory_items(status, category_id, branch_id, division_id);

-- Optimize table structure
ALTER TABLE inventory_items 
  ADD COLUMN IF NOT EXISTS search_text TEXT GENERATED ALWAYS AS 
  (CONCAT_WS(' ', name, description, serial_number, assigned_to, merek, manufacturer)) STORED;

-- Add fulltext index for better search performance
CREATE FULLTEXT INDEX IF NOT EXISTS idx_inventory_fulltext ON inventory_items(search_text);

-- Update table engine for better performance (if not already InnoDB)
ALTER TABLE inventory_items ENGINE=InnoDB;
ALTER TABLE categories ENGINE=InnoDB;
ALTER TABLE branches ENGINE=InnoDB;
ALTER TABLE divisions ENGINE=InnoDB;
ALTER TABLE inventory_logs ENGINE=InnoDB;

-- Optimize table settings
ALTER TABLE inventory_items ROW_FORMAT=DYNAMIC;
ALTER TABLE categories ROW_FORMAT=DYNAMIC;
ALTER TABLE branches ROW_FORMAT=DYNAMIC;
ALTER TABLE divisions ROW_FORMAT=DYNAMIC;
ALTER TABLE inventory_logs ROW_FORMAT=DYNAMIC;

-- Add partitioning for inventory_logs if table is large (optional)
-- ALTER TABLE inventory_logs PARTITION BY RANGE (YEAR(effective_date)) (
--   PARTITION p2023 VALUES LESS THAN (2024),
--   PARTITION p2024 VALUES LESS THAN (2025),
--   PARTITION p2025 VALUES LESS THAN (2026),
--   PARTITION p_future VALUES LESS THAN MAXVALUE
-- );

-- Analyze tables for better query optimization
ANALYZE TABLE inventory_items;
ANALYZE TABLE categories;
ANALYZE TABLE branches;
ANALYZE TABLE divisions;
ANALYZE TABLE inventory_logs;