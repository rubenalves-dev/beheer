package billing

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) Repository {
	return &repository{q: q}
}

func (r *repository) CreateInvoice(ctx context.Context, arg db.CreateInvoiceParams) (db.Invoice, error) {
	return r.q.CreateInvoice(ctx, arg)
}

func (r *repository) GetInvoiceByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error) {
	return r.q.GetInvoiceByID(ctx, db.GetInvoiceByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListInvoicesByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.Invoice, error) {
	return r.q.ListInvoicesByMember(ctx, db.ListInvoicesByMemberParams{
		MemberID:       memberID,
		OrganizationID: orgID,
	})
}

func (r *repository) ListInvoicesByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListInvoicesByOrganizationRow, error) {
	return r.q.ListInvoicesByOrganization(ctx, orgID)
}

func (r *repository) UpdateInvoiceStatus(ctx context.Context, arg db.UpdateInvoiceStatusParams) (db.Invoice, error) {
	return r.q.UpdateInvoiceStatus(ctx, arg)
}

func (r *repository) CreateInvoiceItem(ctx context.Context, arg db.CreateInvoiceItemParams) (db.InvoiceItem, error) {
	return r.q.CreateInvoiceItem(ctx, arg)
}

func (r *repository) ListInvoiceItems(ctx context.Context, invoiceID uuid.UUID) ([]db.InvoiceItem, error) {
	return r.q.ListInvoiceItems(ctx, invoiceID)
}

func (r *repository) CreateSubscription(ctx context.Context, arg db.CreateSubscriptionParams) (db.Subscription, error) {
	return r.q.CreateSubscription(ctx, arg)
}

func (r *repository) GetSubscriptionByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error) {
	return r.q.GetSubscriptionByID(ctx, db.GetSubscriptionByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListSubscriptionsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListSubscriptionsByMemberRow, error) {
	return r.q.ListSubscriptionsByMember(ctx, db.ListSubscriptionsByMemberParams{
		MemberID:       memberID,
		OrganizationID: orgID,
	})
}

func (r *repository) UpdateSubscriptionStatus(ctx context.Context, arg db.UpdateSubscriptionStatusParams) (db.Subscription, error) {
	return r.q.UpdateSubscriptionStatus(ctx, arg)
}
