CREATE OR REPLACE FUNCTION current_setting_safe(key text)
    RETURNS text AS $$
BEGIN
    RETURN current_setting(key, true);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION items_history_trigger()
    RETURNS trigger AS $$
DECLARE
    v_actor_id uuid;
    v_actor_role text;
BEGIN
    v_actor_id := (current_setting_safe('app.current_user_id'))::uuid;
    v_actor_role := current_setting_safe('app.current_user_role');

    IF v_actor_id IS NULL THEN
        RAISE WARNING 'current_user_id not set — history record will have null actor_id';
    END IF;

    IF (TG_OP = 'INSERT') THEN
        INSERT INTO item_history(item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (NEW.id, 'INSERT', v_actor_id, v_actor_role, NULL, to_jsonb(NEW.*));
        RETURN NEW;

    ELSIF (TG_OP = 'UPDATE') THEN
        INSERT INTO item_history(item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (NEW.id, 'UPDATE', v_actor_id, v_actor_role, to_jsonb(OLD.*), to_jsonb(NEW.*));
        NEW.updated_at := now();
        RETURN NEW;

    ELSIF (TG_OP = 'DELETE') THEN
        INSERT INTO item_history(item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (OLD.id, 'DELETE', v_actor_id, v_actor_role, to_jsonb(OLD.*), NULL);
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_history ON items;

CREATE TRIGGER trg_items_history_insert_update
    AFTER INSERT OR UPDATE ON items
    FOR EACH ROW EXECUTE FUNCTION items_history_trigger();

CREATE TRIGGER trg_items_history_delete
    BEFORE DELETE ON items
    FOR EACH ROW EXECUTE FUNCTION items_history_trigger();
