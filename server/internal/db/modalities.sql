-- name: CreateModality :one
INSERT INTO modalities (
    organization_id, name, notes
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetModalityByID :one
SELECT * FROM modalities
WHERE id = $1 AND organization_id = $2;

-- name: ListModalities :many
SELECT * FROM modalities
WHERE organization_id = $1
ORDER BY name ASC;

-- name: UpdateModality :one
UPDATE modalities
SET 
    name = $3,
    notes = $4,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;

-- name: CreateSeason :one
INSERT INTO seasons (
    organization_id, name, start_at, end_at
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetSeasonByID :one
SELECT * FROM seasons
WHERE id = $1 AND organization_id = $2;

-- name: ListSeasons :many
SELECT * FROM seasons
WHERE organization_id = $1
ORDER BY start_at DESC;

-- name: UpdateSeason :one
UPDATE seasons
SET 
    name = $3,
    start_at = $4,
    end_at = $5,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;

-- name: CreateModalityPrice :one
INSERT INTO modality_prices (
    organization_id, season_id, modality_id, enrollment_fee, annuity_fee, 
    annuity_athlete_fee, medical_exam_fee, monthly_fee, pack_six_lessons_fee
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING *;

-- name: GetModalityPriceByID :one
SELECT * FROM modality_prices
WHERE id = $1 AND organization_id = $2;

-- name: ListModalityPricesBySeason :many
SELECT 
    mp.*,
    m.name as modality_name
FROM modality_prices mp
JOIN modalities m ON mp.modality_id = m.id
WHERE mp.season_id = $1 AND mp.organization_id = $2
ORDER BY m.name ASC;

-- name: UpdateModalityPrice :one
UPDATE modality_prices
SET 
    enrollment_fee = $3,
    annuity_fee = $4,
    annuity_athlete_fee = $5,
    medical_exam_fee = $6,
    monthly_fee = $7,
    pack_six_lessons_fee = $8,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;

-- name: CreateWeightCategory :one
INSERT INTO weight_categories (
    organization_id, modality_id, name, min_weight, max_weight, gender
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetWeightCategoryByID :one
SELECT * FROM weight_categories
WHERE id = $1 AND organization_id = $2;

-- name: ListWeightCategoriesByModality :many
SELECT * FROM weight_categories
WHERE modality_id = $1 AND organization_id = $2
ORDER BY min_weight ASC;

-- name: UpdateWeightCategory :one
UPDATE weight_categories
SET 
    name = $3,
    min_weight = $4,
    max_weight = $5,
    gender = $6,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;
