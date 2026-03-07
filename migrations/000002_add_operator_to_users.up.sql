-- Add operator_id to users table
ALTER TABLE users ADD COLUMN operator_id UUID REFERENCES operators(id);

-- Create index for performance
CREATE INDEX idx_users_operator ON users(operator_id);

-- Create a default operator for demo/testing
INSERT INTO operators (id, name, contact_info, is_active)
VALUES ('00000000-0000-0000-0000-000000000001', 'Demo Bus Company', 'demo@bustrack.com', true)
ON CONFLICT DO NOTHING;