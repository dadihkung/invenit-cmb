-- Manual setup for InvenIT database
-- Run these commands in your MySQL client

-- Switch to invenIT database
USE invenIT;

-- Create users table in invenIT database
CREATE TABLE IF NOT EXISTS `users` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `username` varchar(100) NOT NULL,
  `full_name` varchar(150) NOT NULL,
  `email` varchar(150) DEFAULT NULL,
  `role` enum('admin','user') NOT NULL DEFAULT 'user',
  `branch_id` int(11) NOT NULL,
  `created_at` timestamp NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`),
  KEY `branch_id` (`branch_id`),
  CONSTRAINT `users_ibfk_1` FOREIGN KEY (`branch_id`) REFERENCES `branches` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Add missing branch for monitoring user
INSERT IGNORE INTO `branches` (`id`, `code`, `name`) VALUES (5, 'monitoring', 'Monitoring');

-- Insert users from fore_app database
INSERT IGNORE INTO `users` (`username`, `full_name`, `email`, `role`, `branch_id`) 
VALUES 
('developer', 'Usamah Ikhwana Fadhlih', 'usamah@cakrawalamitrabersama.co.id', 'admin', 4),
('monitoring', 'Idris', 'idris@cakrawalamitrabersama.co.id', 'admin', 5);

-- Add sample inventory items
INSERT IGNORE INTO `inventory_items` (`category_id`, `name`, `description`, `serial_number`, `vendor`, `cost`, `purchase_date`) VALUES
(1, 'Dell Latitude 5520', 'Business laptop with Intel i5 processor', 'DL5520001', 'Dell Technologies', 1200.00, '2024-01-15'),
(1, 'HP EliteBook 840', 'Professional laptop for development', 'HP840002', 'HP Inc.', 1350.00, '2024-02-20'),
(2, 'Dell OptiPlex 7090', 'Desktop computer for office use', 'DO7090001', 'Dell Technologies', 800.00, '2024-01-10'),
(3, 'Samsung 27 Monitor', '4K UHD monitor for design work', 'SM27001', 'Samsung', 450.00, '2024-03-05'),
(4, 'Windows 11 Pro', 'Operating system license', 'WIN11PRO001', 'Microsoft', 199.00, '2024-01-01'),
(5, 'Office 365 Business', 'Productivity suite license', 'O365BIZ001', 'Microsoft', 150.00, '2024-01-01');

-- Add sample assignments
INSERT IGNORE INTO `inventory_assignments` (`inventory_id`, `branch_id`, `assigned_to`, `status`, `assigned_date`) VALUES
(1, 4, 'Usamah Ikhwana Fadhlih', 'in-use', '2024-01-16'),
(2, 5, 'Idris', 'in-use', '2024-02-21'),
(3, 4, 'Available', 'available', NULL),
(4, 4, 'Design Team', 'in-use', '2024-03-06'),
(5, 4, 'Usamah Ikhwana Fadhlih', 'in-use', '2024-01-02'),
(6, 5, 'Idris', 'in-use', '2024-01-02');