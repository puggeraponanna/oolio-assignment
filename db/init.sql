CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    category TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    items JSONB NOT NULL,
    coupon_code TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS coupons (
    code VARCHAR(10) NOT NULL,
    file_id INT NOT NULL,
    PRIMARY KEY (code, file_id)
);

CREATE INDEX IF NOT EXISTS idx_coupons_code ON coupons(code);

-- Insert some initial mock products
INSERT INTO products (name, price, category) VALUES
('Chicken Waffle', 12.99, 'Waffle'),
('Classic Burger', 9.50, 'Burger'),
('Veggie Pizza', 15.00, 'Pizza'),
('Iced Coffee', 4.50, 'Beverage')
ON CONFLICT DO NOTHING;
