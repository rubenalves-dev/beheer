package membership

import (
	"context"

	"github.com/google/uuid"
	"github.com/rubenalves-dev/beheer/internal/db"
)

type MemberProfile struct {
	Member  db.Member
	Athlete *db.Athlete
}

type CreateMemberParams struct {
	OrganizationID    uuid.UUID
	FullName          string
	Email             *string
	Phone             *string
	Address           *string
	ZipCode           *string
	City              *string
	Country           *string
	Nif               *string
	DocumentType      *db.DocumentType
	DocumentValue     *string
	Birthday          *string // date format
	PlaceOfBirth      *string
	Gender            *db.Gender
	Occupation        *string
	ProfilePictureUrl *string
}

type Repository interface {
	CreateMember(ctx context.Context, arg db.CreateMemberParams) (db.Member, error)
	GetMemberByID(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Member, error)
	ListMembers(ctx context.Context, orgID uuid.UUID) ([]db.Member, error)
	UpdateMember(ctx context.Context, arg db.UpdateMemberParams) (db.Member, error)
	ArchiveMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error
	GetMemberFullProfile(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.GetMemberFullProfileRow, error)
	UpsertAthlete(ctx context.Context, arg db.UpsertAthleteParams) (db.Athlete, error)
}

type Service interface {
	CreateMember(ctx context.Context, params CreateMemberParams) (db.Member, error)
	GetMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.Member, error)
	ListMembers(ctx context.Context, orgID uuid.UUID) ([]db.Member, error)
	UpdateMember(ctx context.Context, id uuid.UUID, params CreateMemberParams) (db.Member, error)
	ArchiveMember(ctx context.Context, id uuid.UUID, orgID uuid.UUID) error
	GetFullProfile(ctx context.Context, id uuid.UUID, orgID uuid.UUID) (db.GetMemberFullProfileRow, error)
}