-- migrations/000002_pos_schema.down.sql

-- ============================================================================
-- Rollback POS Schema - Remove all POS tables and related objects
-- ============================================================================

-- Drop views first
DROP VIEW IF EXISTS v_daily_sales_report;
DROP VIEW IF EXISTS v_orders_summary;
DROP VIEW IF EXISTS v_menu_items_with_category;

-- Drop triggers
DROP TRIGGER IF EXISTS update_daily_sales_summary_updated_at ON daily_sales_summary;
DROP TRIGGER IF EXISTS update_inventory_items_updated_at ON inventory_items;
DROP TRIGGER IF EXISTS update_orders_updated_at ON orders;
DROP TRIGGER IF EXISTS update_customers_updated_at ON customers;
DROP TRIGGER IF EXISTS update_staff_updated_at ON staff;
DROP TRIGGER IF EXISTS update_menu_items_updated_at ON menu_items;
DROP TRIGGER IF EXISTS update_menu_categories_updated_at ON menu_categories;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse order (respecting foreign key constraints)
DROP TABLE IF EXISTS daily_sales_summary;
DROP TABLE IF EXISTS stock_movements;
DROP TABLE IF EXISTS inventory_items;
DROP TABLE IF EXISTS payment_transactions;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS customers;
DROP TABLE IF EXISTS staff;
DROP TABLE IF EXISTS menu_items;
DROP TABLE IF EXISTS menu_categories;

-- Note: We don't drop the uuid-ossp extension as it might be used by other parts of the system
