package modality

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

func (r *repository) CreateModality(ctx context.Context, arg db.CreateModalityParams) (db.Modality, error) {
	return r.q.CreateModality(ctx, arg)
}

func (r *repository) GetModalityByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Modality, error) {
	return r.q.GetModalityByID(ctx, db.GetModalityByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListModalities(ctx context.Context, orgID uuid.UUID) ([]db.Modality, error) {
	return r.q.ListModalities(ctx, orgID)
}

func (r *repository) UpdateModality(ctx context.Context, arg db.UpdateModalityParams) (db.Modality, error) {
	return r.q.UpdateModality(ctx, arg)
}

func (r *repository) CreateSeason(ctx context.Context, arg db.CreateSeasonParams) (db.Season, error) {
	return r.q.CreateSeason(ctx, arg)
}

func (r *repository) GetSeasonByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Season, error) {
	return r.q.GetSeasonByID(ctx, db.GetSeasonByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListSeasons(ctx context.Context, orgID uuid.UUID) ([]db.Season, error) {
	return r.q.ListSeasons(ctx, orgID)
}

func (r *repository) UpdateSeason(ctx context.Context, arg db.UpdateSeasonParams) (db.Season, error) {
	return r.q.UpdateSeason(ctx, arg)
}

func (r *repository) CreateModalityPrice(ctx context.Context, arg db.CreateModalityPriceParams) (db.ModalityPrice, error) {
	return r.q.CreateModalityPrice(ctx, arg)
}

func (r *repository) GetModalityPriceByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.ModalityPrice, error) {
	return r.q.GetModalityPriceByID(ctx, db.GetModalityPriceByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListModalityPricesBySeason(ctx context.Context, seasonID uuid.UUID, orgID uuid.UUID) ([]db.ListModalityPricesBySeasonRow, error) {
	return r.q.ListModalityPricesBySeason(ctx, db.ListModalityPricesBySeasonParams{
		SeasonID:       seasonID,
		OrganizationID: orgID,
	})
}

func (r *repository) UpdateModalityPrice(ctx context.Context, arg db.UpdateModalityPriceParams) (db.ModalityPrice, error) {
	return r.q.UpdateModalityPrice(ctx, arg)
}

func (r *repository) CreateWeightCategory(ctx context.Context, arg db.CreateWeightCategoryParams) (db.WeightCategory, error) {
	return r.q.CreateWeightCategory(ctx, arg)
}

func (r *repository) GetWeightCategoryByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.WeightCategory, error) {
	return r.q.GetWeightCategoryByID(ctx, db.GetWeightCategoryByIDParams{
		ID:             id,
		OrganizationID: orgID,
	})
}

func (r *repository) ListWeightCategoriesByModality(ctx context.Context, modalityID uuid.UUID, orgID uuid.UUID) ([]db.WeightCategory, error) {
	return r.q.ListWeightCategoriesByModality(ctx, db.ListWeightCategoriesByModalityParams{
		ModalityID:     modalityID,
		OrganizationID: orgID,
	})
}

func (r *repository) UpdateWeightCategory(ctx context.Context, arg db.UpdateWeightCategoryParams) (db.WeightCategory, error) {
	return r.q.UpdateWeightCategory(ctx, arg)
}