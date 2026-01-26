package modality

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

func (s *service) CreateModality(ctx context.Context, orgID uuid.UUID, name string, notes *string) (db.Modality, error) {
	arg := db.CreateModalityParams{
		OrganizationID: orgID,
		Name:           name,
	}
	if notes != nil {
		arg.Notes = pgtype.Text{String: *notes, Valid: true}
	}
	return s.repo.CreateModality(ctx, arg)
}

func (s *service) GetModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Modality, error) {
	return s.repo.GetModalityByID(ctx, id, orgID)
}

func (s *service) ListModalities(ctx context.Context, orgID uuid.UUID) ([]db.Modality, error) {
	return s.repo.ListModalities(ctx, orgID)
}

func (s *service) UpdateModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, notes *string) (db.Modality, error) {
	arg := db.UpdateModalityParams{
		ID:             id,
		OrganizationID: orgID,
		Name:           name,
	}
	if notes != nil {
		arg.Notes = pgtype.Text{String: *notes, Valid: true}
	}
	return s.repo.UpdateModality(ctx, arg)
}

func (s *service) CreateSeason(ctx context.Context, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error) {
	start, err := time.Parse(time.RFC3339, startAt)
	if err != nil {
		return db.Season{}, err
	}
	end, err := time.Parse(time.RFC3339, endAt)
	if err != nil {
		return db.Season{}, err
	}

	arg := db.CreateSeasonParams{
		OrganizationID: orgID,
		Name:           name,
		StartAt:        pgtype.Timestamptz{Time: start, Valid: true},
		EndAt:          pgtype.Timestamptz{Time: end, Valid: true},
	}
	return s.repo.CreateSeason(ctx, arg)
}

func (s *service) GetSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Season, error) {
	return s.repo.GetSeasonByID(ctx, id, orgID)
}

func (s *service) ListSeasons(ctx context.Context, orgID uuid.UUID) ([]db.Season, error) {
	return s.repo.ListSeasons(ctx, orgID)
}

func (s *service) UpdateSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error) {
	start, err := time.Parse(time.RFC3339, startAt)
	if err != nil {
		return db.Season{}, err
	}
	end, err := time.Parse(time.RFC3339, endAt)
	if err != nil {
		return db.Season{}, err
	}

	arg := db.UpdateSeasonParams{
		ID:             id,
		OrganizationID: orgID,
		Name:           name,
		StartAt:        pgtype.Timestamptz{Time: start, Valid: true},
		EndAt:          pgtype.Timestamptz{Time: end, Valid: true},
	}
	return s.repo.UpdateSeason(ctx, arg)
}

func (s *service) CreateModalityPrice(ctx context.Context, params db.CreateModalityPriceParams) (db.ModalityPrice, error) {
	return s.repo.CreateModalityPrice(ctx, params)
}

func (s *service) GetModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.ModalityPrice, error) {
	return s.repo.GetModalityPriceByID(ctx, id, orgID)
}

func (s *service) ListModalityPrices(ctx context.Context, seasonID uuid.UUID, orgID uuid.UUID) ([]db.ListModalityPricesBySeasonRow, error) {
	return s.repo.ListModalityPricesBySeason(ctx, seasonID, orgID)
}

func (s *service) UpdateModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID, params db.UpdateModalityPriceParams) (db.ModalityPrice, error) {
	params.ID = id
	params.OrganizationID = orgID
	return s.repo.UpdateModalityPrice(ctx, params)
}

func (s *service) CreateWeightCategory(ctx context.Context, arg db.CreateWeightCategoryParams) (db.WeightCategory, error) {
	return s.repo.CreateWeightCategory(ctx, arg)
}

func (s *service) GetWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.WeightCategory, error) {
	return s.repo.GetWeightCategoryByID(ctx, id, orgID)
}

func (s *service) ListWeightCategories(ctx context.Context, modalityID uuid.UUID, orgID uuid.UUID) ([]db.WeightCategory, error) {
	return s.repo.ListWeightCategoriesByModality(ctx, modalityID, orgID)
}

func (s *service) UpdateWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID, arg db.UpdateWeightCategoryParams) (db.WeightCategory, error) {
	arg.ID = id
	arg.OrganizationID = orgID
	return s.repo.UpdateWeightCategory(ctx, arg)
}