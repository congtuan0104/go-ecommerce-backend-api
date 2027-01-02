-- +goose Up
CREATE TABLE accounts (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email VARCHAR(254) NOT NULL,
  password_hash TEXT NOT NULL,
  account_type TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'PENDING_VERIFICATION',
  email_verified_at TIMESTAMPTZ,
  last_login_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_accounts_email UNIQUE (email),
  CONSTRAINT uq_accounts_id_type UNIQUE (id, account_type),
  CONSTRAINT ck_accounts_email CHECK (
    email <> ''
    AND email = LOWER(BTRIM(email))
  ),
  CONSTRAINT ck_accounts_type CHECK (account_type IN ('CUSTOMER', 'EMPLOYEE')),
  CONSTRAINT ck_accounts_status CHECK (
    status IN ('PENDING_VERIFICATION', 'ACTIVE', 'DISABLED')
  ),
  CONSTRAINT ck_accounts_customer_verification CHECK (
    account_type <> 'CUSTOMER'
    OR status <> 'ACTIVE'
    OR email_verified_at IS NOT NULL
  )
);

-- +goose Down
DROP TABLE accounts;