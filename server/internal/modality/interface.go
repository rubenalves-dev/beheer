package modality

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type Repository interface {
	CreateModality(ctx context.Context, arg db.CreateModalityParams) (db.Modality, error)
	GetModalityByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Modality, error)
	ListModalities(ctx context.Context, orgID uuid.UUID) ([]db.Modality, error)
	UpdateModality(ctx context.Context, arg db.UpdateModalityParams) (db.Modality, error)

	CreateSeason(ctx context.Context, arg db.CreateSeasonParams) (db.Season, error)
	GetSeasonByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Season, error)
	ListSeasons(ctx context.Context, orgID uuid.UUID) ([]db.Season, error)
	UpdateSeason(ctx context.Context, arg db.UpdateSeasonParams) (db.Season, error)

	CreateModalityPrice(ctx context.Context, arg db.CreateModalityPriceParams) (db.ModalityPrice, error)
	GetModalityPriceByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.ModalityPrice, error)
	ListModalityPricesBySeason(ctx context.Context, seasonID uuid.UUID, orgID uuid.UUID) ([]db.ListModalityPricesBySeasonRow, error)
	UpdateModalityPrice(ctx context.Context, arg db.UpdateModalityPriceParams) (db.ModalityPrice, error)

	CreateWeightCategory(ctx context.Context, arg db.CreateWeightCategoryParams) (db.WeightCategory, error)
	GetWeightCategoryByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.WeightCategory, error)
	ListWeightCategoriesByModality(ctx context.Context, modalityID uuid.UUID, orgID uuid.UUID) ([]db.WeightCategory, error)
	UpdateWeightCategory(ctx context.Context, arg db.UpdateWeightCategoryParams) (db.WeightCategory, error)
}

type Service interface {
	CreateModality(ctx context.Context, orgID uuid.UUID, name string, notes *string) (db.Modality, error)
	GetModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Modality, error)
	ListModalities(ctx context.Context, orgID uuid.UUID) ([]db.Modality, error)
	UpdateModality(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, notes *string) (db.Modality, error)

	CreateSeason(ctx context.Context, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error)
	GetSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Season, error)
	ListSeasons(ctx context.Context, orgID uuid.UUID) ([]db.Season, error)
	UpdateSeason(ctx context.Context, id uuid.UUID, orgID uuid.UUID, name string, startAt, endAt string) (db.Season, error)

	CreateModalityPrice(ctx context.Context, params db.CreateModalityPriceParams) (db.ModalityPrice, error)
	GetModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.ModalityPrice, error)
	ListModalityPrices(ctx context.Context, seasonID uuid.UUID, orgID uuid.UUID) ([]db.ListModalityPricesBySeasonRow, error)
	UpdateModalityPrice(ctx context.Context, id uuid.UUID, orgID uuid.UUID, params db.UpdateModalityPriceParams) (db.ModalityPrice, error)

	CreateWeightCategory(ctx context.Context, arg db.CreateWeightCategoryParams) (db.WeightCategory, error)
	GetWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.WeightCategory, error)
	ListWeightCategories(ctx context.Context, modalityID uuid.UUID, orgID uuid.UUID) ([]db.WeightCategory, error)
	UpdateWeightCategory(ctx context.Context, id uuid.UUID, orgID uuid.UUID, arg db.UpdateWeightCategoryParams) (db.WeightCategory, error)
}