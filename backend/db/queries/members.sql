-- name: CreateMember :one
INSERT INTO members (
    google_sub, email, name, phone_number, place_of_birth, date_of_birth,
    address, instagram_username, blood_type, emergency_contact_name,
    emergency_contact_phone_number, motorbike_name, motorbike_selfie_link_path,
    motorbike_brand, motorbike_type, plate_number, rider_photo_link_path
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $17
)
RETURNING *;

-- name: GetMemberByID :one
SELECT * FROM members
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetMemberByGoogleSub :one
SELECT * FROM members
WHERE google_sub = $1 AND deleted_at IS NULL;

-- name: GetMemberByEmail :one
SELECT * FROM members
WHERE email = $1 AND deleted_at IS NULL;

-- name: BackfillGoogleSub :one
UPDATE members
SET google_sub = $2
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: CountPendingRegistrations :one
SELECT count(*) FROM members
WHERE status = 'PENDING_APPROVAL' AND deleted_at IS NULL;

-- name: CountMembers :one
SELECT count(*) FROM members
WHERE deleted_at IS NULL;

-- name: ListPendingRegistrations :many
SELECT id, name, email, created_at FROM members
WHERE status = 'PENDING_APPROVAL' AND deleted_at IS NULL
ORDER BY created_at;

-- name: ListMembers :many
SELECT * FROM members
WHERE deleted_at IS NULL
ORDER BY created_at;

-- name: UpdateMemberStatus :one
UPDATE members
SET status = $2, remarks = $3, approved_at = $4, role = $5,
    membership_expires_at = $6
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SetMembershipExpiry :one
UPDATE members
SET membership_expires_at = $2
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateRiderPhoto :execrows
UPDATE members
SET rider_photo_link_path = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateMemberNumber :execrows
UPDATE members
SET member_number = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateMemberProfile :execrows
-- An empty photo link keeps the current photo.
UPDATE members
SET name = sqlc.arg('name'),
    phone_number = sqlc.arg('phone_number'),
    place_of_birth = sqlc.arg('place_of_birth'),
    date_of_birth = sqlc.arg('date_of_birth'),
    address = sqlc.arg('address'),
    instagram_username = sqlc.arg('instagram_username'),
    blood_type = sqlc.arg('blood_type'),
    emergency_contact_name = sqlc.arg('emergency_contact_name'),
    emergency_contact_phone_number = sqlc.arg('emergency_contact_phone_number'),
    motorbike_name = sqlc.arg('motorbike_name'),
    motorbike_brand = sqlc.arg('motorbike_brand'),
    motorbike_type = sqlc.arg('motorbike_type'),
    plate_number = sqlc.arg('plate_number'),
    motorbike_selfie_link_path = COALESCE(NULLIF(sqlc.arg('selfie_link')::text, ''), motorbike_selfie_link_path),
    rider_photo_link_path = COALESCE(NULLIF(sqlc.arg('rider_link')::text, ''), rider_photo_link_path)
WHERE id = sqlc.arg('id') AND deleted_at IS NULL;

-- name: UpdateMemberRole :one
UPDATE members
SET role = $2
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteMember :execrows
UPDATE members
SET deleted_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: CountSuperadmins :one
SELECT count(*) FROM members
WHERE role = 'superadmin' AND deleted_at IS NULL;
