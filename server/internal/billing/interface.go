package billing

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type Repository interface {
	CreateInvoice(ctx context.Context, arg db.CreateInvoiceParams) (db.Invoice, error)
	GetInvoiceByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error)
	ListInvoicesByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.Invoice, error)
	ListInvoicesByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListInvoicesByOrganizationRow, error)
	UpdateInvoiceStatus(ctx context.Context, arg db.UpdateInvoiceStatusParams) (db.Invoice, error)

	CreateInvoiceItem(ctx context.Context, arg db.CreateInvoiceItemParams) (db.InvoiceItem, error)
	ListInvoiceItems(ctx context.Context, invoiceID uuid.UUID) ([]db.InvoiceItem, error)

	CreateSubscription(ctx context.Context, arg db.CreateSubscriptionParams) (db.Subscription, error)
	GetSubscriptionByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error)
	ListSubscriptionsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListSubscriptionsByMemberRow, error)
	UpdateSubscriptionStatus(ctx context.Context, arg db.UpdateSubscriptionStatusParams) (db.Subscription, error)
}

type Service interface {
	CreateInvoice(ctx context.Context, params db.CreateInvoiceParams, items []db.CreateInvoiceItemParams) (db.Invoice, []db.InvoiceItem, error)
	GetInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, []db.InvoiceItem, error)
	ListInvoicesByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.Invoice, error)
	ListInvoicesByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListInvoicesByOrganizationRow, error)
	MarkInvoiceAsPaid(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error)
	CancelInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error)

	CreateSubscription(ctx context.Context, params db.CreateSubscriptionParams) (db.Subscription, error)
	GetSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error)
	ListSubscriptionsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListSubscriptionsByMemberRow, error)
	CancelSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error)
}
