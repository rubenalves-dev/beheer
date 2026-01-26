package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/stretchr/testify/mock"
)

type BillingService struct {
	mock.Mock
}

func (m *BillingService) CreateInvoice(ctx context.Context, params db.CreateInvoiceParams, items []db.CreateInvoiceItemParams) (db.Invoice, []db.InvoiceItem, error) {
	args := m.Called(ctx, params, items)
	return args.Get(0).(db.Invoice), args.Get(1).([]db.InvoiceItem), args.Error(2)
}

func (m *BillingService) GetInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, []db.InvoiceItem, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Invoice), args.Get(1).([]db.InvoiceItem), args.Error(2)
}

func (m *BillingService) ListInvoicesByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.Invoice, error) {
	args := m.Called(ctx, memberID, orgID)
	return args.Get(0).([]db.Invoice), args.Error(1)
}

func (m *BillingService) ListInvoicesByOrganization(ctx context.Context, orgID uuid.UUID) ([]db.ListInvoicesByOrganizationRow, error) {
	args := m.Called(ctx, orgID)
	return args.Get(0).([]db.ListInvoicesByOrganizationRow), args.Error(1)
}

func (m *BillingService) MarkInvoiceAsPaid(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Invoice), args.Error(1)
}

func (m *BillingService) CancelInvoice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Invoice, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Invoice), args.Error(1)
}

func (m *BillingService) CreateSubscription(ctx context.Context, params db.CreateSubscriptionParams) (db.Subscription, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(db.Subscription), args.Error(1)
}

func (m *BillingService) GetSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Subscription), args.Error(1)
}

func (m *BillingService) ListSubscriptionsByMember(ctx context.Context, memberID uuid.UUID, orgID uuid.UUID) ([]db.ListSubscriptionsByMemberRow, error) {
	args := m.Called(ctx, memberID, orgID)
	return args.Get(0).([]db.ListSubscriptionsByMemberRow), args.Error(1)
}

func (m *BillingService) CancelSubscription(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Subscription, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Subscription), args.Error(1)
}
