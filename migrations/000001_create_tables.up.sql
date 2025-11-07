CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE audit_action AS ENUM ('INSERT', 'UPDATE', 'DELETE');

CREATE TABLE users (
        id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
        username text NOT NULL UNIQUE,
        password_hash text NOT NULL,
        role text NOT NULL CHECK (role IN ('admin', 'manager', 'viewer')),
        created_at timestamptz DEFAULT now()
);

CREATE TABLE items (
        id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
        sku text NOT NULL UNIQUE,
        title text NOT NULL,
        description text,
        quantity integer NOT NULL DEFAULT 0,
        created_by uuid REFERENCES users(id) ON DELETE SET NULL,
        created_at timestamptz DEFAULT now(),
        updated_at timestamptz DEFAULT now()
);

CREATE INDEX idx_items_sku ON items(sku);

CREATE TABLE item_history (
        id bigserial PRIMARY KEY,
        item_id uuid REFERENCES items(id) ON DELETE CASCADE,
        action audit_action NOT NULL,
        actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
        actor_role text NOT NULL,
        recorded_at timestamptz DEFAULT now(),
        old_data jsonb,
        new_data jsonb
);

CREATE INDEX idx_item_history_item_id_recorded_at_desc ON item_history(item_id, recorded_at DESC);
