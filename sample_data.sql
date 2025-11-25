-- Sample printer data insertion
-- First, let's make sure we have the required categories, divisions, and branches

-- Insert Printer category if it doesn't exist
INSERT IGNORE INTO categories (name, type, description) VALUES ('Printer', 'HARDWARE', 'Printing devices');

-- Insert divisions if they don't exist
INSERT IGNORE INTO divisions (name, description) VALUES 
('ADMIN UMUM', 'Admin Umum & CPC Division'),
('AKUNTING', 'Accounting Division'),
('CPC', 'CPC Division'),
('GA', 'General Affairs Division'),
('KACAB', 'Branch Manager Division'),
('MONITORING', 'Monitoring Division'),
('OPERASIONAL', 'Operational Division'),
('RBC', 'RBC Division');

-- Insert branch if it doesn't exist
INSERT IGNORE INTO branches (name, address, phone) VALUES ('Pusat', 'Head Office', '');

-- Get the IDs we need
SET @printer_category_id = (SELECT id FROM categories WHERE name = 'Printer' LIMIT 1);
SET @pusat_branch_id = (SELECT id FROM branches WHERE name = 'Pusat' LIMIT 1);
SET @admin_umum_div_id = (SELECT id FROM divisions WHERE name = 'ADMIN UMUM' LIMIT 1);
SET @akunting_div_id = (SELECT id FROM divisions WHERE name = 'AKUNTING' LIMIT 1);
SET @cpc_div_id = (SELECT id FROM divisions WHERE name = 'CPC' LIMIT 1);
SET @ga_div_id = (SELECT id FROM divisions WHERE name = 'GA' LIMIT 1);
SET @kacab_div_id = (SELECT id FROM divisions WHERE name = 'KACAB' LIMIT 1);
SET @monitoring_div_id = (SELECT id FROM divisions WHERE name = 'MONITORING' LIMIT 1);
SET @operasional_div_id = (SELECT id FROM divisions WHERE name = 'OPERASIONAL' LIMIT 1);
SET @rbc_div_id = (SELECT id FROM divisions WHERE name = 'RBC' LIMIT 1);

-- Insert printer inventory items
INSERT INTO inventory_items (
    category_id, name, status, assigned_to, division_id, branch_id, cost, 
    purchase_date, created_by, created_at
) VALUES 
(@printer_category_id, 'Printer Admin Umum & CPC', 'USING', 'Admin Umum & CPC', @admin_umum_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Akunting', 'USING', 'Akunting Pusat', @akunting_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Akunting', 'USING', 'Akunting Pusat', @akunting_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Akunting', 'USING', 'Akunting Jatinegara', @akunting_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer CPC Pusat 1', 'USING', 'CPC Jatinegara', @cpc_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer CPC Pusat 2', 'USING', 'CPC Jatinegara', @cpc_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer GA', 'USING', 'GA Pusat', @ga_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer GA', 'USING', 'GA Pusat', @ga_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer GA', 'USING', 'GA Pusat', @ga_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer GA', 'USING', 'GA Pusat', @ga_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer KACAB Jatinegara', 'USING', 'KACAB Jatinegara', @kacab_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Monitoring CR & Scheduler Pusat', 'DISPOSING', 'Monitoirng CR Cabang Jatinegara', @monitoring_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Monitoring CR & Scheduler Pusat', 'USING', 'Monitoirng CR & Scheduler', @monitoring_div_id, @pusat_branch_id, 2520000, '2024-04-01', 'system', NOW()),
(@printer_category_id, 'Printer Monitoring FLM & Koordinator Pusat', 'USING', 'Monitoring FLM & Koordinator', @monitoring_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Monitoring LFM & Koordinator Pusat', 'DISPOSING', 'Printer Monitoring LFM & Koordinator Pusat', @monitoring_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer Operasional', 'USING', 'Operational Jatinegara', @operasional_div_id, @pusat_branch_id, 0, NULL, 'system', NOW()),
(@printer_category_id, 'Printer RBC', 'USING', 'RBC Jatinegara', @rbc_div_id, @pusat_branch_id, 0, NULL, 'system', NOW());