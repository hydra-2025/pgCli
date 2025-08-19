-- Test data for PostgreSQL CLI integration tests
-- This file contains SQL statements to set up a test environment

-- Create test table
CREATE TABLE IF NOT EXISTS test_users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert test data
INSERT INTO test_users (name, email) VALUES 
    ('John Doe', 'john@example.com'),
    ('Jane Smith', 'jane@example.com'),
    ('Bob Johnson', 'bob@example.com')
ON CONFLICT (email) DO NOTHING;

-- Create test view
CREATE OR REPLACE VIEW user_summary AS 
SELECT 
    COUNT(*) as total_users,
    MIN(created_at) as first_user_created,
    MAX(created_at) as last_user_created
FROM test_users;