-- name: CreateMember :one
INSERT INTO members (
    organization_id, full_name, email, phone, address, zip_code, city, country, 
    nif, document_type, document_value, birthday, place_of_birth, gender, 
    occupation, profile_picture_url, gdpr_accepted_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
) RETURNING *;

-- name: GetMemberByID :one
SELECT * FROM members
WHERE id = $1 AND organization_id = $2 AND archived_at IS NULL;

-- name: ListMembers :many
SELECT * FROM members
WHERE organization_id = $1 AND archived_at IS NULL
ORDER BY full_name ASC;

-- name: UpdateMember :one
UPDATE members
SET 
    full_name = $3,
    email = $4,
    phone = $5,
    address = $6,
    zip_code = $7,
    city = $8,
    country = $9,
    nif = $10,
    document_type = $11,
    document_value = $12,
    birthday = $13,
    place_of_birth = $14,
    gender = $15,
    occupation = $16,
    profile_picture_url = $17,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;

-- name: ArchiveMember :exec
UPDATE members
SET archived_at = NOW()
WHERE id = $1 AND organization_id = $2;

-- name: UpsertAthlete :one
INSERT INTO athletes (
    member_id, is_federated, federation_id, is_competitor, 
    insurance_number, weight, height, medical_exam_expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (member_id) DO UPDATE SET
    is_federated = EXCLUDED.is_federated,
    federation_id = EXCLUDED.federation_id,
    is_competitor = EXCLUDED.is_competitor,
    insurance_number = EXCLUDED.insurance_number,
    weight = EXCLUDED.weight,
    height = EXCLUDED.height,
    medical_exam_expires_at = EXCLUDED.medical_exam_expires_at
RETURNING *;

-- name: GetMemberFullProfile :one
SELECT 
    m.*, 
    a.is_federated, a.federation_id, a.is_competitor, a.insurance_number, 
    a.weight, a.height, a.pack_lessons_remaining, a.medical_exam_expires_at,
    lg.full_name as guardian_full_name, lg.relationship as guardian_relationship
FROM members m
LEFT JOIN athletes a ON m.id = a.member_id
LEFT JOIN legal_guardians lg ON m.id = lg.member_id
WHERE m.id = $1 AND m.organization_id = $2 AND m.archived_at IS NULL;

-- name: CreateGraduation :one
INSERT INTO graduations (
    member_id, date, degree, notes
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: ListMemberGraduations :many
SELECT * FROM graduations
WHERE member_id = $1
ORDER BY date DESC;

-- name: CreateDocumentRequirement :one
INSERT INTO document_requirements (
    organization_id, name, description, scope, modality_id
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: ListDocumentRequirements :many
SELECT * FROM document_requirements
WHERE organization_id = $1
ORDER BY name ASC;

-- name: UploadMemberDocument :one
INSERT INTO member_documents (
    member_id, requirement_id, file_path, file_name, file_type, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: ListMemberDocuments :many
SELECT 
    md.*,
    dr.name as requirement_name
FROM member_documents md
JOIN document_requirements dr ON md.requirement_id = dr.id
WHERE md.member_id = $1
ORDER BY md.uploaded_at DESC;
