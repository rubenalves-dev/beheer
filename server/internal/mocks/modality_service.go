package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/stretchr/testify/mock"
)

type ModalityService struct {
	mock.Mock
}

func (m *ModalityService) CreateModality(ctx context.Context, orgID uuid.UUID, name string, notes *string) (db.Modality, error) {
	args := m.Called(ctx, orgID, name, notes)
	return args.Get(0).(db.Modality), args.Error(1)
}

func (m *ModalityService) GetModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Modality, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Modality), args.Error(1)
}

func (m *ModalityService) ListModalities(ctx context.Context, orgID uuid.UUID) ([]db.Modality, error) {
	args := m.Called(ctx, orgID)
	return args.Get(0).([]db.Modality), args.Error(1)
}

func (m *ModalityService) UpdateModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, notes *string) (db.Modality, error) {
	args := m.Called(ctx, id, orgID, name, notes)
	return args.Get(0).(db.Modality), args.Error(1)
}

func (m *ModalityService) CreateSeason(ctx context.Context, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error) {
	args := m.Called(ctx, orgID, name, startAt, endAt)
	return args.Get(0).(db.Season), args.Error(1)
}

func (m *ModalityService) GetSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Season, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.Season), args.Error(1)
}

func (m *ModalityService) ListSeasons(ctx context.Context, orgID uuid.UUID) ([]db.Season, error) {
	args := m.Called(ctx, orgID)
	return args.Get(0).([]db.Season), args.Error(1)
}

func (m *ModalityService) UpdateSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error) {
	args := m.Called(ctx, id, orgID, name, startAt, endAt)
	return args.Get(0).(db.Season), args.Error(1)
}

func (m *ModalityService) CreateModalityPrice(ctx context.Context, params db.CreateModalityPriceParams) (db.ModalityPrice, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(db.ModalityPrice), args.Error(1)
}

func (m *ModalityService) GetModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.ModalityPrice, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.ModalityPrice), args.Error(1)
}

func (m *ModalityService) ListModalityPrices(ctx context.Context, seasonID uuid.UUID, orgID uuid.UUID) ([]db.ListModalityPricesBySeasonRow, error) {
	args := m.Called(ctx, seasonID, orgID)
	return args.Get(0).([]db.ListModalityPricesBySeasonRow), args.Error(1)
}

func (m *ModalityService) UpdateModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID, params db.UpdateModalityPriceParams) (db.ModalityPrice, error) {
	args := m.Called(ctx, id, orgID, params)
	return args.Get(0).(db.ModalityPrice), args.Error(1)
}

func (m *ModalityService) CreateWeightCategory(ctx context.Context, arg db.CreateWeightCategoryParams) (db.WeightCategory, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(db.WeightCategory), args.Error(1)
}

func (m *ModalityService) GetWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.WeightCategory, error) {
	args := m.Called(ctx, id, orgID)
	return args.Get(0).(db.WeightCategory), args.Error(1)
}

func (m *ModalityService) ListWeightCategories(ctx context.Context, modalityID uuid.UUID, orgID uuid.UUID) ([]db.WeightCategory, error) {
	args := m.Called(ctx, modalityID, orgID)
	return args.Get(0).([]db.WeightCategory), args.Error(1)
}

func (m *ModalityService) UpdateWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID, arg db.UpdateWeightCategoryParams) (db.WeightCategory, error) {
	args := m.Called(ctx, id, orgID, arg)
	return args.Get(0).(db.WeightCategory), args.Error(1)
}
