-- name: CreateInvoice :one
INSERT INTO invoices (
    organization_id, member_id, total_amount, total_discount, final_amount, 
    currency, due_date, notes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;

-- name: GetInvoiceByID :one
SELECT * FROM invoices
WHERE id = $1 AND organization_id = $2;

-- name: ListInvoicesByMember :many
SELECT * FROM invoices
WHERE member_id = $1 AND organization_id = $2
ORDER BY issued_at DESC;

-- name: ListInvoicesByOrganization :many
SELECT 
    i.*,
    m.full_name as member_name
FROM invoices i
JOIN members m ON i.member_id = m.id
WHERE i.organization_id = $1
ORDER BY i.issued_at DESC;

-- name: UpdateInvoiceStatus :one
UPDATE invoices
SET 
    paid_at = $3,
    canceled_at = $4,
    refunded_at = $5,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;

-- name: CreateInvoiceItem :one
INSERT INTO invoice_items (
    invoice_id, description, amount, quantity, tax_rate, type
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: ListInvoiceItems :many
SELECT * FROM invoice_items
WHERE invoice_id = $1
ORDER BY created_at ASC;

-- name: CreateSubscription :one
INSERT INTO subscriptions (
    organization_id, member_id, modality_price_id, period, start_date, end_date
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetSubscriptionByID :one
SELECT * FROM subscriptions
WHERE id = $1 AND organization_id = $2;

-- name: ListSubscriptionsByMember :many
SELECT 
    s.*,
    m.name as modality_name,
    se.name as season_name
FROM subscriptions s
JOIN modality_prices mp ON s.modality_price_id = mp.id
JOIN modalities m ON mp.modality_id = m.id
JOIN seasons se ON mp.season_id = se.id
WHERE s.member_id = $1 AND s.organization_id = $2
ORDER BY s.start_date DESC;

-- name: UpdateSubscriptionStatus :one
UPDATE subscriptions
SET 
    canceled_at = $3,
    paused_at = $4,
    end_date = $5,
    updated_at = NOW()
WHERE id = $1 AND organization_id = $2
RETURNING *;
