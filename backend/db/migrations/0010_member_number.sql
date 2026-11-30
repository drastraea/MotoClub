-- +goose Up
-- The number printed on a member's card, editable by a superadmin. It is kept
-- apart from id so that changing it never affects sign-in sessions or card QR
-- codes, which refer to id.

ALTER TABLE members ADD COLUMN member_number bigint;

-- Everyone keeps the number they have today.
UPDATE members SET member_number = id;
ALTER TABLE members ALTER COLUMN member_number SET NOT NULL;

-- Deleted rows are exempt: some still carry a number made only of 4s.
ALTER TABLE members ADD CONSTRAINT members_member_number_check CHECK (
    deleted_at IS NOT NULL
    OR (member_number BETWEEN 1 AND 999999999 AND member_number::text !~ '^4+$')
);

CREATE UNIQUE INDEX members_member_number_key ON members (member_number)
    WHERE deleted_at IS NULL;

-- New members carry on from where numbering is now.
CREATE SEQUENCE members_member_number_seq OWNED BY members.member_number;
SELECT setval('members_member_number_seq', last_value, is_called) FROM members_id_seq;

-- +goose StatementBegin
CREATE FUNCTION assign_member_number() RETURNS trigger AS $$
BEGIN
    IF NEW.member_number IS NULL THEN
        LOOP
            NEW.member_number := nextval('members_member_number_seq');
            -- Skip numbers made only of 4s and numbers already handed out by hand.
            EXIT WHEN NEW.member_number::text !~ '^4+$' AND NOT EXISTS (
                SELECT 1 FROM members
                WHERE member_number = NEW.member_number AND deleted_at IS NULL
            );
        END LOOP;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER members_assign_member_number
    BEFORE INSERT ON members
    FOR EACH ROW EXECUTE FUNCTION assign_member_number();

-- +goose Down
DROP TRIGGER members_assign_member_number ON members;
DROP FUNCTION assign_member_number();
-- Also drops the index, the constraint and the sequence.
ALTER TABLE members DROP COLUMN member_number;
