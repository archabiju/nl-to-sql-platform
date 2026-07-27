-- Business sample schema (demo data for NL→SQL)
CREATE TABLE IF NOT EXISTS customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    department VARCHAR(100),
    region VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    customer_id INT REFERENCES customers(id),
    amount DECIMAL(12, 2) NOT NULL,
    status VARCHAR(50) DEFAULT 'completed',
    order_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    price DECIMAL(10, 2) NOT NULL
);

-- Query audit log (for observability + Power BI)
CREATE TABLE IF NOT EXISTS query_logs (
    id SERIAL PRIMARY KEY,
    request_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(100) DEFAULT 'demo-user',
    org_id VARCHAR(100) DEFAULT 'demo-org',
    question TEXT NOT NULL,
    generated_sql TEXT,
    status VARCHAR(50) NOT NULL,
    row_count INT DEFAULT 0,
    latency_ms INT DEFAULT 0,
    llm_tokens INT DEFAULT 0,
    rag_chunks_used INT DEFAULT 0,
    error_message TEXT,
    feedback INT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS query_metrics_daily (
    metric_date DATE PRIMARY KEY,
    total_queries INT DEFAULT 0,
    successful_queries INT DEFAULT 0,
    failed_queries INT DEFAULT 0,
    avg_latency_ms DECIMAL(10, 2) DEFAULT 0,
    unique_users INT DEFAULT 0
);

-- RAG schema knowledge base
CREATE TABLE IF NOT EXISTS schema_chunks (
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    embedding JSONB,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Sample business data
INSERT INTO customers (name, email, department, region) VALUES
    ('Acme Corp', 'contact@acme.com', 'Sales', 'North America'),
    ('Globex Inc', 'info@globex.com', 'Marketing', 'Europe'),
    ('Initech', 'hello@initech.com', 'Sales', 'North America'),
    ('Umbrella Co', 'sales@umbrella.com', 'Sales', 'Asia'),
    ('Stark Industries', 'biz@stark.com', 'Engineering', 'North America');

INSERT INTO products (name, category, price) VALUES
    ('Enterprise License', 'Software', 9999.00),
    ('Support Plan', 'Services', 499.00),
    ('Analytics Module', 'Software', 2499.00),
    ('Training Package', 'Services', 1999.00);

INSERT INTO orders (customer_id, amount, status, order_date) VALUES
    -- 2021
    (1, 45000.00, 'completed', '2021-03-15'),
    (2, 38000.00, 'completed', '2021-06-20'),
    (3, 22000.00, 'completed', '2021-09-10'),
    (4, 51000.00, 'completed', '2021-11-25'),
    (5, 28000.00, 'completed', '2021-12-05'),
    -- 2022
    (1, 52000.00, 'completed', '2022-02-14'),
    (2, 41000.00, 'completed', '2022-05-18'),
    (3, 35000.00, 'completed', '2022-08-22'),
    (4, 48000.00, 'completed', '2022-10-30'),
    (5, 33000.00, 'completed', '2022-12-12'),
    -- 2023
    (1, 61000.00, 'completed', '2023-01-20'),
    (2, 47000.00, 'completed', '2023-04-15'),
    (3, 39000.00, 'completed', '2023-07-08'),
    (4, 55000.00, 'completed', '2023-09-25'),
    (5, 42000.00, 'completed', '2023-11-18'),
    -- 2024
    (1, 72000.00, 'completed', '2024-02-10'),
    (2, 58000.00, 'completed', '2024-05-22'),
    (3, 45000.00, 'completed', '2024-08-14'),
    (4, 67000.00, 'completed', '2024-10-05'),
    (5, 51000.00, 'completed', '2024-12-20'),
    -- 2025
    (1, 15000.00, 'completed', '2025-01-15'),
    (1, 8500.00, 'completed', '2025-02-20'),
    (2, 22000.00, 'completed', '2025-01-10'),
    (3, 5500.00, 'completed', '2025-03-05'),
    (4, 31000.00, 'completed', '2025-02-28'),
    (5, 12000.00, 'completed', '2025-03-15'),
    (1, 4200.00, 'pending', '2025-04-01'),
    (2, 9800.00, 'completed', '2025-04-10');

-- RAG knowledge: schema + glossary + golden SQL examples
INSERT INTO schema_chunks (content, source_type, metadata) VALUES
    ('Table: customers — columns: id, name, email, department, region, created_at. Stores customer/account records.', 'schema', '{"table": "customers"}'),
    ('Table: orders — columns: id, customer_id, amount, status, order_date, created_at. amount is revenue in USD. Links to customers via customer_id.', 'schema', '{"table": "orders"}'),
    ('Table: products — columns: id, name, category, price. Product catalog.', 'schema', '{"table": "products"}'),
    ('Business term: revenue = SUM(orders.amount) where status = ''completed''', 'glossary', '{"term": "revenue"}'),
    ('Business term: customer = row in customers table', 'glossary', '{"term": "customer"}'),
    ('Golden SQL: Company revenue last 5 years — SELECT EXTRACT(YEAR FROM order_date)::INT AS year, SUM(amount) AS revenue FROM orders WHERE status = ''completed'' AND order_date >= CURRENT_DATE - INTERVAL ''5 years'' GROUP BY EXTRACT(YEAR FROM order_date) ORDER BY year ASC', 'example', '{"intent": "revenue by year"}'),
    ('Golden SQL: Top customers by revenue — SELECT c.name, SUM(o.amount) AS revenue FROM customers c JOIN orders o ON c.id = o.customer_id WHERE o.status = ''completed'' GROUP BY c.id, c.name ORDER BY revenue DESC LIMIT 10', 'example', '{"intent": "top customers revenue"}'),
    ('Golden SQL: Orders by region — SELECT c.region, COUNT(o.id) AS order_count, SUM(o.amount) AS total FROM customers c JOIN orders o ON c.id = o.customer_id GROUP BY c.region', 'example', '{"intent": "orders by region"}'),
    ('Golden SQL: Recent orders — SELECT c.name, o.amount, o.order_date FROM orders o JOIN customers c ON o.customer_id = c.id ORDER BY o.order_date DESC LIMIT 20', 'example', '{"intent": "recent orders"}'),
    ('Policy: Only SELECT queries allowed. Always use read-only access. Max 1000 rows.', 'policy', '{}');

-- Pre-aggregate for Power BI demo
INSERT INTO query_metrics_daily (metric_date, total_queries, successful_queries, failed_queries, avg_latency_ms, unique_users)
VALUES (CURRENT_DATE, 0, 0, 0, 0, 0)
ON CONFLICT (metric_date) DO NOTHING;
-- Organization RBAC: departments, users, roles
-- Roles: admin (add+delete+view all), editor (add+view dept), viewer (view only dept)

CREATE TABLE IF NOT EXISTS organizations (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    org_id INT REFERENCES organizations(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(org_id, name)
);

-- role: admin | editor | viewer
CREATE TABLE IF NOT EXISTS org_users (
    id SERIAL PRIMARY KEY,
    org_id INT REFERENCES organizations(id),
    department_id INT REFERENCES departments(id),
    email VARCHAR(255) UNIQUE NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'editor', 'viewer')),
    password_hash VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

ALTER TABLE query_logs ADD COLUMN IF NOT EXISTS department_id INT REFERENCES departments(id);

INSERT INTO organizations (id, name) VALUES (1, 'Acme Corporation')
ON CONFLICT DO NOTHING;

INSERT INTO departments (org_id, name, description) VALUES
    (1, 'Sales', 'Sales and revenue teams'),
    (1, 'Marketing', 'Marketing and campaigns'),
    (1, 'Engineering', 'Product and engineering'),
    (1, 'Finance', 'Finance and accounting'),
    (1, 'HR', 'Human resources')
ON CONFLICT DO NOTHING;

-- Password for all demo users: password123
-- bcrypt hash generated for 'password123'
INSERT INTO org_users (org_id, department_id, email, full_name, role, password_hash) VALUES
    (1, NULL, 'admin@acme.com', 'System Admin', 'admin',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 1, 'manager.sales@acme.com', 'Sales Manager', 'editor',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 1, 'viewer.sales@acme.com', 'Sales Analyst', 'viewer',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 2, 'manager.marketing@acme.com', 'Marketing Lead', 'editor',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 2, 'viewer.marketing@acme.com', 'Marketing Viewer', 'viewer',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 3, 'manager.engineering@acme.com', 'Engineering Manager', 'editor',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'),
    (1, 4, 'viewer.finance@acme.com', 'Finance Analyst', 'viewer',
     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy')
ON CONFLICT (email) DO NOTHING;
