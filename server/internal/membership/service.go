package membership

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

func (s *service) CreateMember(ctx context.Context, params CreateMemberParams) (db.Member, error) {
	arg := db.CreateMemberParams{
		OrganizationID: params.OrganizationID,
		FullName:       params.FullName,
	}

	if params.Email != nil {
		arg.Email = pgtype.Text{String: *params.Email, Valid: true}
	}
	if params.Phone != nil {
		arg.Phone = pgtype.Text{String: *params.Phone, Valid: true}
	}
	if params.Address != nil {
		arg.Address = pgtype.Text{String: *params.Address, Valid: true}
	}
	if params.ZipCode != nil {
		arg.ZipCode = pgtype.Text{String: *params.ZipCode, Valid: true}
	}
	if params.City != nil {
		arg.City = pgtype.Text{String: *params.City, Valid: true}
	}
	if params.Country != nil {
		arg.Country = pgtype.Text{String: *params.Country, Valid: true}
	}
	if params.Nif != nil {
		arg.Nif = pgtype.Text{String: *params.Nif, Valid: true}
	}
	if params.DocumentType != nil {
		arg.DocumentType = db.NullDocumentType{DocumentType: *params.DocumentType, Valid: true}
	}
	if params.DocumentValue != nil {
		arg.DocumentValue = pgtype.Text{String: *params.DocumentValue, Valid: true}
	}
	if params.Birthday != nil {
		t, err := time.Parse("2006-01-02", *params.Birthday)
		if err == nil {
			arg.Birthday = pgtype.Date{Time: t, Valid: true}
		}
	}
	if params.PlaceOfBirth != nil {
		arg.PlaceOfBirth = pgtype.Text{String: *params.PlaceOfBirth, Valid: true}
	}
	if params.Gender != nil {
		arg.Gender = db.NullGender{Gender: *params.Gender, Valid: true}
	}
	if params.Occupation != nil {
		arg.Occupation = pgtype.Text{String: *params.Occupation, Valid: true}
	}
	if params.ProfilePictureUrl != nil {
		arg.ProfilePictureUrl = pgtype.Text{String: *params.ProfilePictureUrl, Valid: true}
	}

	return s.repo.CreateMember(ctx, arg)
}

func (s *service) GetMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Member, error) {
	return s.repo.GetMemberByID(ctx, id, orgID)
}

func (s *service) ListMembers(ctx context.Context, orgID uuid.UUID) ([]db.Member, error) {
	return s.repo.ListMembers(ctx, orgID)
}

func (s *service) UpdateMember(ctx context.Context, id uuid.UUID, params CreateMemberParams) (db.Member, error) {
	arg := db.UpdateMemberParams{
		ID:             id,
		OrganizationID: params.OrganizationID,
		FullName:       params.FullName,
	}

	if params.Email != nil {
		arg.Email = pgtype.Text{String: *params.Email, Valid: true}
	}
	if params.Phone != nil {
		arg.Phone = pgtype.Text{String: *params.Phone, Valid: true}
	}
	if params.Address != nil {
		arg.Address = pgtype.Text{String: *params.Address, Valid: true}
	}
	if params.ZipCode != nil {
		arg.ZipCode = pgtype.Text{String: *params.ZipCode, Valid: true}
	}
	if params.City != nil {
		arg.City = pgtype.Text{String: *params.City, Valid: true}
	}
	if params.Country != nil {
		arg.Country = pgtype.Text{String: *params.Country, Valid: true}
	}
	if params.Nif != nil {
		arg.Nif = pgtype.Text{String: *params.Nif, Valid: true}
	}
	if params.DocumentType != nil {
		arg.DocumentType = db.NullDocumentType{DocumentType: *params.DocumentType, Valid: true}
	}
	if params.DocumentValue != nil {
		arg.DocumentValue = pgtype.Text{String: *params.DocumentValue, Valid: true}
	}
	if params.Birthday != nil {
		t, err := time.Parse("2006-01-02", *params.Birthday)
		if err == nil {
			arg.Birthday = pgtype.Date{Time: t, Valid: true}
		}
	}
	if params.PlaceOfBirth != nil {
		arg.PlaceOfBirth = pgtype.Text{String: *params.PlaceOfBirth, Valid: true}
	}
	if params.Gender != nil {
		arg.Gender = db.NullGender{Gender: *params.Gender, Valid: true}
	}
	if params.Occupation != nil {
		arg.Occupation = pgtype.Text{String: *params.Occupation, Valid: true}
	}
	if params.ProfilePictureUrl != nil {
		arg.ProfilePictureUrl = pgtype.Text{String: *params.ProfilePictureUrl, Valid: true}
	}

	return s.repo.UpdateMember(ctx, arg)
}

func (s *service) ArchiveMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error {
	return s.repo.ArchiveMember(ctx, id, orgID)
}

func (s *service) GetFullProfile(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.GetMemberFullProfileRow, error) {
	return s.repo.GetMemberFullProfile(ctx, id, orgID)
}