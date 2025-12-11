-- Initial database setup script
-- This script is automatically executed when the PostgreSQL container starts

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Verify database
SELECT 'Database initialized successfully' AS message;
