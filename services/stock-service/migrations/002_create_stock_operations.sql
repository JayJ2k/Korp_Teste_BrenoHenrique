CREATE TABLE IF NOT EXISTS stock_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    operation_id VARCHAR(150) NOT NULL UNIQUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);