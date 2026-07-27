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
