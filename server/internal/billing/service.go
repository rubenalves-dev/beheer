package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateInvoice(ctx context.Context, params db.CreateInvoiceParams, items []db.CreateInvoiceItemParams) (db.Invoice, []db.InvoiceItem, error) {
	invoice, err := s.repo.CreateInvoice(ctx, params)
	if err != nil {
		return db.Invoice{}, nil, err
	}

	createdItems := make([]db.InvoiceItem, 0, len(items))
	for _, item := range items {
		item.InvoiceID = invoice.ID
		createdItem, err := s.repo.CreateInvoiceItem(ctx, item)
		if err != nil {
			return invoice, createdItems, err
		}
		createdItems = append(createdItems, createdItem)
	}

	return invoice, createdItems, nil
}

func (s *service) GetInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, []db.InvoiceItem, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, id, orgID)
	if err != nil {
		return db.Invoice{}, nil, err
	}

	items, err := s.repo.ListInvoiceItems(ctx, id)
	if err != nil {
		return invoice, nil, err
	}

	return invoice, items, nil
}

func (s *service) ListInvoicesByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.Invoice, error) {
	return s.repo.ListInvoicesByMember(ctx, memberID, orgID)
}

func (s *service) ListInvoicesByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListInvoicesByOrganizationRow, error) {
	return s.repo.ListInvoicesByOrganization(ctx, orgID)
}

func (s *service) MarkInvoiceAsPaid(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error) {
	arg := db.UpdateInvoiceStatusParams{
		ID:             id,
		OrganizationID: orgID,
		PaidAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.repo.UpdateInvoiceStatus(ctx, arg)
}

func (s *service) CancelInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error) {
	arg := db.UpdateInvoiceStatusParams{
		ID:             id,
		OrganizationID: orgID,
		CanceledAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.repo.UpdateInvoiceStatus(ctx, arg)
}

func (s *service) CreateSubscription(ctx context.Context, params db.CreateSubscriptionParams) (db.Subscription, error) {
	return s.repo.CreateSubscription(ctx, params)
}

func (s *service) GetSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error) {
	return s.repo.GetSubscriptionByID(ctx, id, orgID)
}

func (s *service) ListSubscriptionsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListSubscriptionsByMemberRow, error) {
	return s.repo.ListSubscriptionsByMember(ctx, memberID, orgID)
}

func (s *service) CancelSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error) {
	arg := db.UpdateSubscriptionStatusParams{
		ID:             id,
		OrganizationID: orgID,
		CanceledAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
		EndDate:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.repo.UpdateSubscriptionStatus(ctx, arg)
}
