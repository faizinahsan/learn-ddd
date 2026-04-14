-- migrations/000002_pos_schema.up.sql

-- ============================================================================
-- POS (Point of Sale) Schema for Pancake Coin Business
-- ============================================================================

-- Menu Categories Table
-- Stores categories like Pancakes, Drinks, Sides, etc.
CREATE TABLE menu_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    display_order INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Menu Items Table
-- Stores individual menu items with pricing and availability
CREATE TABLE menu_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    category_id UUID NOT NULL REFERENCES menu_categories(id) ON DELETE RESTRICT,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    price DECIMAL(12,2) NOT NULL CHECK (price >= 0),
    cost DECIMAL(12,2) DEFAULT 0 CHECK (cost >= 0),
    is_available BOOLEAN DEFAULT true,
    preparation_time INTEGER DEFAULT 0 CHECK (preparation_time >= 0), -- in minutes
    image_url TEXT,
    sku VARCHAR(50), -- Stock Keeping Unit
    display_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,

    CONSTRAINT unique_active_menu_item UNIQUE (category_id, name) WHERE deleted_at IS NULL
);

-- Staff Table
-- Stores cashiers, managers, and admin users
CREATE TABLE staff (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    employee_id VARCHAR(20) UNIQUE, -- Employee number like EMP001
    name VARCHAR(200) NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'cashier' CHECK (role IN ('cashier', 'manager', 'admin')),
    phone VARCHAR(20),
    email VARCHAR(100),
    hire_date DATE DEFAULT CURRENT_DATE,
    is_active BOOLEAN DEFAULT true,
    last_login TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Customers Table (Optional - for loyalty program)
CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_code VARCHAR(20) UNIQUE, -- CUST001, CUST002
    name VARCHAR(200) NOT NULL,
    phone VARCHAR(20),
    email VARCHAR(100),
    date_of_birth DATE,
    address TEXT,
    loyalty_points INTEGER DEFAULT 0,
    total_spent DECIMAL(15,2) DEFAULT 0,
    visit_count INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Orders Table
-- Main transaction table
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_number VARCHAR(50) UNIQUE NOT NULL,
    staff_id UUID NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
    customer_id UUID REFERENCES customers(id) ON DELETE SET NULL,
    customer_name VARCHAR(200), -- For walk-in customers
    customer_phone VARCHAR(20),

    -- Order totals
    subtotal DECIMAL(15,2) NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    tax_rate DECIMAL(5,4) DEFAULT 0.10, -- 10% tax
    tax_amount DECIMAL(15,2) DEFAULT 0 CHECK (tax_amount >= 0),
    discount_amount DECIMAL(15,2) DEFAULT 0 CHECK (discount_amount >= 0),
    discount_reason VARCHAR(200),
    service_charge DECIMAL(15,2) DEFAULT 0 CHECK (service_charge >= 0),
    total_amount DECIMAL(15,2) NOT NULL DEFAULT 0 CHECK (total_amount >= 0),

    -- Payment info
    payment_method VARCHAR(50) CHECK (payment_method IN ('cash', 'card', 'ewallet', 'bank_transfer', 'qris')),
    payment_status VARCHAR(20) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'partial', 'refunded', 'cancelled')),
    amount_paid DECIMAL(15,2) DEFAULT 0,
    change_amount DECIMAL(15,2) DEFAULT 0,

    -- Order status
    order_status VARCHAR(20) DEFAULT 'new' CHECK (order_status IN ('new', 'confirmed', 'preparing', 'ready', 'completed', 'cancelled')),
    order_type VARCHAR(20) DEFAULT 'dine_in' CHECK (order_type IN ('dine_in', 'takeaway', 'delivery')),

    -- Additional info
    table_number VARCHAR(10),
    notes TEXT,
    special_requests TEXT,
    estimated_ready_time TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    cancellation_reason TEXT,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Order Items Table
-- Detail items in each order
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_item_id UUID NOT NULL REFERENCES menu_items(id) ON DELETE RESTRICT,

    -- Item details at time of order (for historical accuracy)
    menu_item_name VARCHAR(200) NOT NULL, -- Snapshot of name
    menu_item_sku VARCHAR(50),

    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price DECIMAL(12,2) NOT NULL CHECK (unit_price >= 0),
    total_price DECIMAL(15,2) NOT NULL CHECK (total_price >= 0),

    special_instructions TEXT,
    is_cancelled BOOLEAN DEFAULT false,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    cancellation_reason TEXT,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Payment Transactions Table
-- For tracking multiple payments per order
CREATE TABLE payment_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    transaction_number VARCHAR(50) UNIQUE NOT NULL,

    payment_method VARCHAR(50) NOT NULL CHECK (payment_method IN ('cash', 'card', 'ewallet', 'bank_transfer', 'qris')),
    amount DECIMAL(15,2) NOT NULL CHECK (amount > 0),

    -- Card/Digital payment details
    card_number_masked VARCHAR(20), -- Last 4 digits only
    card_type VARCHAR(20), -- visa, mastercard, etc
    approval_code VARCHAR(50),
    reference_number VARCHAR(100),

    -- E-wallet details
    ewallet_provider VARCHAR(50), -- gopay, ovo, dana, etc
    ewallet_phone VARCHAR(20),

    transaction_status VARCHAR(20) DEFAULT 'pending' CHECK (transaction_status IN ('pending', 'success', 'failed', 'cancelled', 'refunded')),
    processed_at TIMESTAMP WITH TIME ZONE,

    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Inventory Items Table (Basic inventory tracking)
CREATE TABLE inventory_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(200) NOT NULL,
    category VARCHAR(100), -- flour, milk, chocolate, etc
    unit VARCHAR(50) NOT NULL, -- kg, liter, pcs, etc
    current_stock DECIMAL(10,3) NOT NULL DEFAULT 0,
    minimum_stock DECIMAL(10,3) DEFAULT 0,
    maximum_stock DECIMAL(10,3),
    cost_per_unit DECIMAL(12,2),
    supplier VARCHAR(200),
    supplier_contact VARCHAR(100),
    last_restocked_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Stock Movements Table
-- Track inventory in/out movements
CREATE TABLE stock_movements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    inventory_item_id UUID NOT NULL REFERENCES inventory_items(id) ON DELETE CASCADE,
    movement_type VARCHAR(20) NOT NULL CHECK (movement_type IN ('in', 'out', 'adjustment', 'waste', 'transfer')),
    quantity DECIMAL(10,3) NOT NULL,
    unit_cost DECIMAL(12,2),
    total_cost DECIMAL(15,2),

    -- Reference to what caused this movement
    reference_type VARCHAR(50), -- purchase, sale, waste, adjustment, etc
    reference_id UUID, -- Could reference order_id, purchase_id, etc
    reference_number VARCHAR(100),

    reason VARCHAR(200),
    notes TEXT,
    staff_id UUID REFERENCES staff(id) ON DELETE SET NULL,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Daily Sales Summary Table (For reporting)
CREATE TABLE daily_sales_summary (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    business_date DATE NOT NULL,
    staff_id UUID REFERENCES staff(id) ON DELETE SET NULL,

    -- Sales metrics
    total_orders INTEGER DEFAULT 0,
    total_items_sold INTEGER DEFAULT 0,
    gross_sales DECIMAL(15,2) DEFAULT 0,
    total_discounts DECIMAL(15,2) DEFAULT 0,
    total_tax DECIMAL(15,2) DEFAULT 0,
    net_sales DECIMAL(15,2) DEFAULT 0,

    -- Payment breakdown
    cash_sales DECIMAL(15,2) DEFAULT 0,
    card_sales DECIMAL(15,2) DEFAULT 0,
    ewallet_sales DECIMAL(15,2) DEFAULT 0,

    -- Order type breakdown
    dine_in_orders INTEGER DEFAULT 0,
    takeaway_orders INTEGER DEFAULT 0,
    delivery_orders INTEGER DEFAULT 0,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(business_date, staff_id)
);

-- ============================================================================
-- INDEXES for Performance
-- ============================================================================

-- Menu indexes
CREATE INDEX idx_menu_categories_active ON menu_categories(is_active);
CREATE INDEX idx_menu_categories_display_order ON menu_categories(display_order);
CREATE INDEX idx_menu_items_category ON menu_items(category_id);
CREATE INDEX idx_menu_items_available ON menu_items(is_available) WHERE deleted_at IS NULL;
CREATE INDEX idx_menu_items_deleted ON menu_items(deleted_at);
CREATE INDEX idx_menu_items_sku ON menu_items(sku) WHERE sku IS NOT NULL;

-- Staff indexes
CREATE INDEX idx_staff_active ON staff(is_active);
CREATE INDEX idx_staff_role ON staff(role);
CREATE INDEX idx_staff_employee_id ON staff(employee_id) WHERE employee_id IS NOT NULL;

-- Customer indexes
CREATE INDEX idx_customers_phone ON customers(phone) WHERE phone IS NOT NULL;
CREATE INDEX idx_customers_active ON customers(is_active);
CREATE INDEX idx_customers_code ON customers(customer_code) WHERE customer_code IS NOT NULL;

-- Order indexes
CREATE INDEX idx_orders_staff ON orders(staff_id);
CREATE INDEX idx_orders_customer ON orders(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_orders_date ON orders(created_at);
CREATE INDEX idx_orders_business_date ON orders(DATE(created_at));
CREATE INDEX idx_orders_status ON orders(order_status);
CREATE INDEX idx_orders_payment_status ON orders(payment_status);
CREATE INDEX idx_orders_number ON orders(order_number);
CREATE INDEX idx_orders_phone ON orders(customer_phone) WHERE customer_phone IS NOT NULL;

-- Order items indexes
CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_menu ON order_items(menu_item_id);
CREATE INDEX idx_order_items_date ON order_items(created_at);

-- Payment indexes
CREATE INDEX idx_payment_transactions_order ON payment_transactions(order_id);
CREATE INDEX idx_payment_transactions_method ON payment_transactions(payment_method);
CREATE INDEX idx_payment_transactions_status ON payment_transactions(transaction_status);
CREATE INDEX idx_payment_transactions_date ON payment_transactions(created_at);

-- Inventory indexes
CREATE INDEX idx_inventory_items_active ON inventory_items(is_active);
CREATE INDEX idx_inventory_items_category ON inventory_items(category);
CREATE INDEX idx_stock_movements_item ON stock_movements(inventory_item_id);
CREATE INDEX idx_stock_movements_type ON stock_movements(movement_type);
CREATE INDEX idx_stock_movements_date ON stock_movements(created_at);
CREATE INDEX idx_stock_movements_reference ON stock_movements(reference_type, reference_id);

-- Daily summary indexes
CREATE INDEX idx_daily_sales_date ON daily_sales_summary(business_date);
CREATE INDEX idx_daily_sales_staff ON daily_sales_summary(staff_id);

-- ============================================================================
-- SAMPLE DATA for Pancake Coin Business
-- ============================================================================

-- Insert Menu Categories
INSERT INTO menu_categories (name, description, display_order) VALUES
('Pancakes', 'Various pancake flavors and styles - our signature items', 1),
('Drinks', 'Hot and cold beverages to complement your meal', 2),
('Sides & Snacks', 'Additional items and light snacks', 3),
('Desserts', 'Sweet treats and desserts', 4),
('Breakfast Combos', 'Complete breakfast meal combinations', 5);

-- Insert Menu Items
INSERT INTO menu_items (category_id, name, description, price, cost, preparation_time, sku, display_order) VALUES
-- Pancakes
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Original Pancake', 'Classic fluffy pancake with butter and maple syrup', 15000, 8000, 10, 'PAN001', 1),
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Chocolate Pancake', 'Rich chocolate pancake with chocolate sauce and chocolate chips', 18000, 10000, 12, 'PAN002', 2),
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Strawberry Pancake', 'Fresh strawberry pancake with strawberry sauce and whipped cream', 20000, 12000, 15, 'PAN003', 3),
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Banana Pancake', 'Banana pancake with sliced banana, honey, and nuts', 17000, 9000, 12, 'PAN004', 4),
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Blueberry Pancake', 'Blueberry pancake with fresh blueberries and cream', 19000, 11000, 13, 'PAN005', 5),
((SELECT id FROM menu_categories WHERE name = 'Pancakes'), 'Nutella Pancake', 'Pancake with Nutella spread and hazelnuts', 22000, 13000, 12, 'PAN006', 6),

-- Drinks
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Hot Coffee', 'Fresh brewed arabica coffee', 8000, 3000, 5, 'DRK001', 1),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Iced Coffee', 'Cold brew coffee with ice', 9000, 3500, 3, 'DRK002', 2),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Cappuccino', 'Espresso with steamed milk foam', 12000, 5000, 7, 'DRK003', 3),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Hot Chocolate', 'Rich hot chocolate with marshmallow', 10000, 4000, 5, 'DRK004', 4),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Iced Tea', 'Refreshing iced tea with lemon', 6000, 2000, 3, 'DRK005', 5),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Fresh Orange Juice', 'Freshly squeezed orange juice', 12000, 6000, 5, 'DRK006', 6),
((SELECT id FROM menu_categories WHERE name = 'Drinks'), 'Mineral Water', 'Bottled mineral water', 3000, 1500, 1, 'DRK007', 7),

-- Sides & Snacks
((SELECT id FROM menu_categories WHERE name = 'Sides & Snacks'), 'French Fries', 'Crispy golden french fries with ketchup', 12000, 5000, 8, 'SID001', 1),
((SELECT id FROM menu_categories WHERE name = 'Sides & Snacks'), 'Chicken Wings', 'Spicy chicken wings (6 pieces)', 18000, 10000, 15, 'SID002', 2),
((SELECT id FROM menu_categories WHERE name = 'Sides & Snacks'), 'Onion Rings', 'Crispy onion rings with ranch dip', 10000, 4000, 8, 'SID003', 3),
((SELECT id FROM menu_categories WHERE name = 'Sides & Snacks'), 'Garlic Bread', 'Toasted garlic bread (4 slices)', 8000, 3000, 5, 'SID004', 4),

-- Desserts
((SELECT id FROM menu_categories WHERE name = 'Desserts'), 'Ice Cream Scoop', 'Single scoop of vanilla/chocolate ice cream', 8000, 3000, 2, 'DES001', 1),
((SELECT id FROM menu_categories WHERE name = 'Desserts'), 'Chocolate Brownie', 'Warm chocolate brownie with ice cream', 15000, 7000, 10, 'DES002', 2),
((SELECT id FROM menu_categories WHERE name = 'Desserts'), 'Fruit Salad', 'Fresh mixed fruit salad', 12000, 6000, 5, 'DES003', 3),

-- Breakfast Combos
((SELECT id FROM menu_categories WHERE name = 'Breakfast Combos'), 'Pancake Combo A', 'Original pancake + hot coffee + fruit salad', 25000, 15000, 15, 'CMB001', 1),
((SELECT id FROM menu_categories WHERE name = 'Breakfast Combos'), 'Pancake Combo B', 'Chocolate pancake + iced tea + french fries', 28000, 17000, 18, 'CMB002', 2),
((SELECT id FROM menu_categories WHERE name = 'Breakfast Combos'), 'Family Combo', '2 pancakes + 2 drinks + 1 side (for sharing)', 45000, 28000, 20, 'CMB003', 3);

-- Insert Staff
INSERT INTO staff (employee_id, name, username, password_hash, role, phone, email) VALUES
('EMP001', 'Administrator', 'admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin', '081234567890', 'admin@pancakecoin.com'),
('EMP002', 'Manager Toko', 'manager', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'manager', '081234567891', 'manager@pancakecoin.com'),
('EMP003', 'Siti Kasir', 'kasir1', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'cashier', '081234567892', 'kasir1@pancakecoin.com'),
('EMP004', 'Budi Kasir', 'kasir2', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'cashier', '081234567893', 'kasir2@pancakecoin.com'),
('EMP005', 'Andi Kasir', 'kasir3', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'cashier', '081234567894', 'kasir3@pancakecoin.com');

-- Insert Sample Customers
INSERT INTO customers (customer_code, name, phone, email, loyalty_points) VALUES
('CUST001', 'John Doe', '081111111111', 'john@email.com', 150),
('CUST002', 'Jane Smith', '081222222222', 'jane@email.com', 75),
('CUST003', 'Bob Wilson', '081333333333', 'bob@email.com', 200),
('CUST004', 'Alice Brown', '081444444444', 'alice@email.com', 50);

-- Insert Basic Inventory Items
INSERT INTO inventory_items (name, category, unit, current_stock, minimum_stock, cost_per_unit, supplier) VALUES
('Tepung Terigu', 'Bahan Utama', 'kg', 50.0, 10.0, 12000, 'Supplier Tepung ABC'),
('Telur Ayam', 'Bahan Utama', 'kg', 20.0, 5.0, 25000, 'Peternakan Sejahtera'),
('Susu Cair', 'Bahan Utama', 'liter', 30.0, 8.0, 15000, 'Dairy Farm'),
('Mentega', 'Bahan Utama', 'kg', 10.0, 2.0, 45000, 'Dairy Farm'),
('Gula Pasir', 'Bahan Utama', 'kg', 25.0, 5.0, 14000, 'Supplier Gula XYZ'),
('Coklat Bubuk', 'Topping', 'kg', 8.0, 2.0, 35000, 'Chocolate Supplier'),
('Strawberry Fresh', 'Topping', 'kg', 5.0, 1.0, 40000, 'Fresh Fruit Market'),
('Pisang', 'Topping', 'kg', 10.0, 2.0, 15000, 'Fresh Fruit Market'),
('Kopi Arabica', 'Minuman', 'kg', 15.0, 3.0, 80000, 'Coffee Roaster Premium'),
('Teh Celup', 'Minuman', 'box', 20.0, 5.0, 25000, 'Tea Supplier'),
('Kentang', 'Sides', 'kg', 30.0, 8.0, 12000, 'Vegetable Supplier'),
('Minyak Goreng', 'Bahan Utama', 'liter', 20.0, 5.0, 18000, 'Oil Supplier');

-- ============================================================================
-- TRIGGERS for Auto-updating timestamps and calculations
-- ============================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply triggers to tables with updated_at columns
CREATE TRIGGER update_menu_categories_updated_at BEFORE UPDATE ON menu_categories FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_menu_items_updated_at BEFORE UPDATE ON menu_items FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_staff_updated_at BEFORE UPDATE ON staff FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_customers_updated_at BEFORE UPDATE ON customers FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_orders_updated_at BEFORE UPDATE ON orders FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_inventory_items_updated_at BEFORE UPDATE ON inventory_items FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_daily_sales_summary_updated_at BEFORE UPDATE ON daily_sales_summary FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- VIEWS for Common Queries
-- ============================================================================

-- View for menu items with category info
CREATE VIEW v_menu_items_with_category AS
SELECT
    mi.id,
    mi.name,
    mi.description,
    mi.price,
    mi.cost,
    mi.is_available,
    mi.preparation_time,
    mi.sku,
    mi.display_order,
    mc.name as category_name,
    mc.id as category_id,
    (mi.price - mi.cost) as profit_margin,
    CASE
        WHEN mi.cost > 0 THEN ROUND(((mi.price - mi.cost) / mi.price * 100), 2)
        ELSE 0
    END as profit_percentage
FROM menu_items mi
JOIN menu_categories mc ON mi.category_id = mc.id
WHERE mi.deleted_at IS NULL
ORDER BY mc.display_order, mi.display_order;

-- View for order summary with staff info
CREATE VIEW v_orders_summary AS
SELECT
    o.id,
    o.order_number,
    o.created_at,
    o.total_amount,
    o.payment_status,
    o.order_status,
    o.payment_method,
    s.name as staff_name,
    s.username as staff_username,
    COALESCE(c.name, o.customer_name) as customer_name,
    o.customer_phone,
    COUNT(oi.id) as total_items
FROM orders o
JOIN staff s ON o.staff_id = s.id
LEFT JOIN customers c ON o.customer_id = c.id
LEFT JOIN order_items oi ON o.id = oi.order_id AND oi.is_cancelled = false
GROUP BY o.id, s.name, s.username, c.name
ORDER BY o.created_at DESC;

-- View for daily sales report
CREATE VIEW v_daily_sales_report AS
SELECT
    DATE(o.created_at) as business_date,
    COUNT(o.id) as total_orders,
    SUM(o.total_amount) as gross_sales,
    SUM(o.discount_amount) as total_discounts,
    SUM(o.tax_amount) as total_tax,
    SUM(o.total_amount - o.discount_amount) as net_sales,
    SUM(CASE WHEN o.payment_method = 'cash' THEN o.total_amount ELSE 0 END) as cash_sales,
    SUM(CASE WHEN o.payment_method = 'card' THEN o.total_amount ELSE 0 END) as card_sales,
    SUM(CASE WHEN o.payment_method IN ('ewallet', 'qris') THEN o.total_amount ELSE 0 END) as digital_sales,
    AVG(o.total_amount) as average_order_value
FROM orders o
WHERE o.payment_status = 'paid'
GROUP BY DATE(o.created_at)
ORDER BY business_date DESC;

-- ============================================================================
-- COMMENTS for Documentation
-- ============================================================================

COMMENT ON TABLE menu_categories IS 'Categories for organizing menu items (Pancakes, Drinks, etc.)';
COMMENT ON TABLE menu_items IS 'Individual menu items with pricing and availability';
COMMENT ON TABLE staff IS 'Staff members including cashiers, managers, and admins';
COMMENT ON TABLE customers IS 'Customer information for loyalty program and order tracking';
COMMENT ON TABLE orders IS 'Main order transactions';
COMMENT ON TABLE order_items IS 'Individual items within each order';
COMMENT ON TABLE payment_transactions IS 'Payment transaction details for each order';
COMMENT ON TABLE inventory_items IS 'Inventory items for stock management';
COMMENT ON TABLE stock_movements IS 'Track inventory movements (in/out/adjustments)';
COMMENT ON TABLE daily_sales_summary IS 'Daily aggregated sales data for reporting';

COMMENT ON COLUMN orders.order_number IS 'Unique order identifier displayed to customers';
COMMENT ON COLUMN orders.tax_rate IS 'Tax rate applied to this order (stored for historical accuracy)';
COMMENT ON COLUMN menu_items.cost IS 'Cost of goods sold for profit calculation';
COMMENT ON COLUMN menu_items.preparation_time IS 'Estimated preparation time in minutes';
COMMENT ON COLUMN staff.employee_id IS 'Human-readable employee identifier';
COMMENT ON COLUMN customers.loyalty_points IS 'Accumulated loyalty points for rewards';
