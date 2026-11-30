-- +goose Up
-- A member's id is their member number, and the club never issues one made only
-- of 4s (4, 44, 444, 4444, ...).

-- +goose StatementBegin
CREATE FUNCTION skip_four_member_ids() RETURNS trigger AS $$
BEGIN
    WHILE NEW.id::text ~ '^4+$' LOOP
        NEW.id := nextval(pg_get_serial_sequence('members', 'id'));
    END LOOP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER members_skip_four_ids
    BEFORE INSERT OR UPDATE OF id ON members
    FOR EACH ROW EXECUTE FUNCTION skip_four_member_ids();

-- Current members holding such a number move to the next free one. Their old
-- number is never issued again, so old sessions and card QR codes just stop
-- resolving.
UPDATE members SET id = DEFAULT
WHERE deleted_at IS NULL AND id::text ~ '^4+$';

-- +goose Down
-- Members moved above keep their new numbers.
DROP TRIGGER members_skip_four_ids ON members;
DROP FUNCTION skip_four_member_ids();
