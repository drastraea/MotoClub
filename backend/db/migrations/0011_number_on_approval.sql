-- +goose Up
-- A member number belongs to real members only: it is given on approval (or to
-- an admin account) and returned when an application is rejected. New numbers
-- fill the smallest gap.

DROP TRIGGER members_assign_member_number ON members;
DROP FUNCTION assign_member_number();
DROP SEQUENCE members_member_number_seq;

ALTER TABLE members ALTER COLUMN member_number DROP NOT NULL;

-- Pending and rejected applicants hand back the numbers they hold today.
UPDATE members SET member_number = NULL
WHERE deleted_at IS NULL AND status <> 'APPROVED' AND role NOT IN ('admin', 'superadmin');

-- +goose StatementBegin
CREATE FUNCTION assign_member_number() RETURNS trigger AS $$
DECLARE
    candidate bigint := 1;
BEGIN
    IF NEW.deleted_at IS NOT NULL THEN
        RETURN NEW;
    END IF;
    IF NEW.status <> 'APPROVED' AND NEW.role NOT IN ('admin', 'superadmin') THEN
        NEW.member_number := NULL;
        RETURN NEW;
    END IF;
    IF NEW.member_number IS NOT NULL THEN
        RETURN NEW;
    END IF;
    -- One assignment at a time, so two approvals cannot pick the same number.
    PERFORM pg_advisory_xact_lock(hashtext('members.member_number'));
    WHILE candidate::text ~ '^4+$' OR EXISTS (
        SELECT 1 FROM members WHERE member_number = candidate AND deleted_at IS NULL
    ) LOOP
        candidate := candidate + 1;
    END LOOP;
    NEW.member_number := candidate;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER members_assign_member_number
    BEFORE INSERT OR UPDATE OF status, role ON members
    FOR EACH ROW EXECUTE FUNCTION assign_member_number();

-- +goose Down
DROP TRIGGER members_assign_member_number ON members;
DROP FUNCTION assign_member_number();

CREATE SEQUENCE members_member_number_seq OWNED BY members.member_number;
SELECT setval('members_member_number_seq', COALESCE(max(member_number), 0) + 1, false) FROM members;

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

-- Give everyone without a number one again.
-- +goose StatementBegin
DO $$
DECLARE
    member_id bigint;
    n bigint;
BEGIN
    FOR member_id IN SELECT id FROM members WHERE member_number IS NULL ORDER BY id LOOP
        LOOP
            n := nextval('members_member_number_seq');
            EXIT WHEN n::text !~ '^4+$';
        END LOOP;
        UPDATE members SET member_number = n WHERE id = member_id;
    END LOOP;
END $$;
-- +goose StatementEnd

ALTER TABLE members ALTER COLUMN member_number SET NOT NULL;

CREATE TRIGGER members_assign_member_number
    BEFORE INSERT ON members
    FOR EACH ROW EXECUTE FUNCTION assign_member_number();
