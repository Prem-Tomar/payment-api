
CREATE TABLE payment_intents (
    merchant_id TEXT NOT NULL,
    id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT payment_intents_pkey
        PRIMARY KEY (merchant_id, id)
);
