-- name: CreateEnrollment :one
INSERT INTO enrollments (
    organization_id, member_id, modality_id, season_id, enrolled_at
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetEnrollmentByID :one
SELECT * FROM enrollments
WHERE id = $1 AND organization_id = $2;

-- name: ListEnrollmentsByMember :many
SELECT 
    e.*,
    m.name as modality_name,
    s.name as season_name
FROM enrollments e
JOIN modalities m ON e.modality_id = m.id
JOIN seasons s ON e.season_id = s.id
WHERE e.member_id = $1 AND e.organization_id = $2
ORDER BY e.enrolled_at DESC;

-- name: ListEnrollmentsByOrganization :many
SELECT 
    e.*,
    mem.full_name as member_name,
    mod.name as modality_name,
    sea.name as season_name
FROM enrollments e
JOIN members mem ON e.member_id = mem.id
JOIN modalities mod ON e.modality_id = mod.id
JOIN seasons sea ON e.season_id = sea.id
WHERE e.organization_id = $1
ORDER BY e.enrolled_at DESC;

-- name: UpdateEnrollmentStatus :one
UPDATE enrollments
SET 
    approved_at = $3,
    rejected_at = $4,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;
