-- Run this if you already initialized the DB with old sample data:
-- psql postgres://nl2sql:nl2sql@localhost:5432/nl2sql -f migrations/seed_revenue_5yr.sql

DELETE FROM orders;

INSERT INTO orders (customer_id, amount, status, order_date) VALUES
    (1, 45000.00, 'completed', '2021-03-15'),
    (2, 38000.00, 'completed', '2021-06-20'),
    (3, 22000.00, 'completed', '2021-09-10'),
    (4, 51000.00, 'completed', '2021-11-25'),
    (5, 28000.00, 'completed', '2021-12-05'),
    (1, 52000.00, 'completed', '2022-02-14'),
    (2, 41000.00, 'completed', '2022-05-18'),
    (3, 35000.00, 'completed', '2022-08-22'),
    (4, 48000.00, 'completed', '2022-10-30'),
    (5, 33000.00, 'completed', '2022-12-12'),
    (1, 61000.00, 'completed', '2023-01-20'),
    (2, 47000.00, 'completed', '2023-04-15'),
    (3, 39000.00, 'completed', '2023-07-08'),
    (4, 55000.00, 'completed', '2023-09-25'),
    (5, 42000.00, 'completed', '2023-11-18'),
    (1, 72000.00, 'completed', '2024-02-10'),
    (2, 58000.00, 'completed', '2024-05-22'),
    (3, 45000.00, 'completed', '2024-08-14'),
    (4, 67000.00, 'completed', '2024-10-05'),
    (5, 51000.00, 'completed', '2024-12-20'),
    (1, 15000.00, 'completed', '2025-01-15'),
    (1, 8500.00, 'completed', '2025-02-20'),
    (2, 22000.00, 'completed', '2025-01-10'),
    (3, 5500.00, 'completed', '2025-03-05'),
    (4, 31000.00, 'completed', '2025-02-28'),
    (5, 12000.00, 'completed', '2025-03-15'),
    (1, 4200.00, 'pending', '2025-04-01'),
    (2, 9800.00, 'completed', '2025-04-10');

INSERT INTO schema_chunks (content, source_type, metadata) VALUES
    ('Golden SQL: Company revenue last 5 years — SELECT EXTRACT(YEAR FROM order_date)::INT AS year, SUM(amount) AS revenue FROM orders WHERE status = ''completed'' AND order_date >= CURRENT_DATE - INTERVAL ''5 years'' GROUP BY EXTRACT(YEAR FROM order_date) ORDER BY year ASC', 'example', '{"intent": "revenue by year"}')
ON CONFLICT DO NOTHING;
