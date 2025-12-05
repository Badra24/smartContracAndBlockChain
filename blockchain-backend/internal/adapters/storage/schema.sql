CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_address VARCHAR(42) NOT NULL,
    payer_address VARCHAR(42),
    amount NUMERIC(78, 0) NOT NULL, -- Supports uint256
    token_address VARCHAR(42), -- NULL for valid ETH
    tx_hash VARCHAR(66) UNIQUE NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING', 'DETECTED', 'CONFIRMED', 'FAILED')),
    block_number BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS block_cursors (
    chain_id BIGINT PRIMARY KEY,
    last_processed_height BIGINT NOT NULL,
    last_processed_hash VARCHAR(66) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_payments_merchant ON payments(merchant_address);
CREATE INDEX idx_payments_status ON payments(status);
