BEGIN;
CREATE TABLE sagas(order_key varchar(64) PRIMARY KEY,sku varchar(32) NOT NULL,quantity integer NOT NULL CHECK(quantity BETWEEN 1 AND 1000),scenario text NOT NULL CHECK(scenario IN('normal','payment_decline','fulfillment_failure')),
 state text NOT NULL DEFAULT 'reserve_pending' CHECK(state IN('reserve_pending','charge_pending','confirm_pending','refund_pending','release_pending','completed','rejected','compensated')),
 reason text NOT NULL DEFAULT '',unit_price_minor bigint NOT NULL DEFAULT 0 CHECK(unit_price_minor>=0),amount_minor bigint NOT NULL DEFAULT 0 CHECK(amount_minor>=0),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),step_attempts integer NOT NULL DEFAULT 0 CHECK(step_attempts>=0),next_attempt_at timestamptz NOT NULL DEFAULT now(),
 lease_token text,lease_until timestamptz,request_id text NOT NULL,last_error text NOT NULL DEFAULT '',created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((lease_token IS NULL)=(lease_until IS NULL)),CHECK(amount_minor=unit_price_minor*quantity));
CREATE INDEX sagas_ready ON sagas(next_attempt_at,created_at) WHERE state NOT IN('completed','rejected','compensated');
CREATE TABLE saga_history(id bigserial PRIMARY KEY,order_key varchar(64) NOT NULL REFERENCES sagas(order_key),from_state text NOT NULL,to_state text NOT NULL,action text NOT NULL,detail text NOT NULL DEFAULT '',created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX history_key ON saga_history(order_key,id);
COMMIT;
