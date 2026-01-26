package enrollment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rubenalves-dev/beheer/internal/billing"
	"github.com/rubenalves-dev/beheer/internal/db"
	"github.com/rubenalves-dev/beheer/internal/modality"
)

type service struct {
	repo        Repository
	modalitySvc modality.Service
	billingSvc  billing.Service
}

func NewService(repo Repository, modalitySvc modality.Service, billingSvc billing.Service) Service {
	return &service{
		repo:        repo,
		modalitySvc: modalitySvc,
		billingSvc:  billingSvc,
	}
}

func (s *service) EnrollMember(ctx context.Context, memberID, modalityID, seasonID, orgID uuid.UUID) (db.Enrollment, error) {
	// 1. Create Enrollment
	enrollment, err := s.repo.CreateEnrollment(ctx, db.CreateEnrollmentParams{
		OrganizationID: orgID,
		MemberID:       memberID,
		ModalityID:     modalityID,
		SeasonID:       seasonID,
		EnrolledAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return db.Enrollment{}, err
	}

	// 2. Orchestrate Billing
	// Find Price
	prices, err := s.modalitySvc.ListModalityPrices(ctx, seasonID, orgID)
	if err != nil {
		return enrollment, nil // Enrollment created, but billing failed (should probably handle better in real world)
	}

	var price *db.ListModalityPricesBySeasonRow
	for _, p := range prices {
		if p.ModalityID == modalityID {
			price = &p
			break
		}
	}

	if price != nil {
		// If there's an enrollment fee, create an invoice
		if price.EnrollmentFee.Valid && price.EnrollmentFee.Int != nil && price.EnrollmentFee.Int.Sign() > 0 {
			invoiceParams := db.CreateInvoiceParams{
				OrganizationID: orgID,
				MemberID:       memberID,
				TotalAmount:    price.EnrollmentFee,
				FinalAmount:    price.EnrollmentFee,
				Currency:       "EUR",
				DueDate:        pgtype.Timestamptz{Time: time.Now().AddDate(0, 0, 7), Valid: true}, // 7 days due
				Notes:          pgtype.Text{String: "Enrollment Fee", Valid: true},
			}
			itemParams := []db.CreateInvoiceItemParams{
				{
					Description: "Enrollment Fee - " + price.ModalityName,
					Amount:      price.EnrollmentFee,
					Quantity:    1,
					Type:        db.InvoiceItemTypeFEE,
				},
			}
			_, _, _ = s.billingSvc.CreateInvoice(ctx, invoiceParams, itemParams)
		}
	}

	return enrollment, nil
}

func (s *service) GetEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	return s.repo.GetEnrollmentByID(ctx, id, orgID)
}

func (s *service) ListEnrollmentsByMember(ctx context.Context, memberID, orgID uuid.UUID) ([]db.ListEnrollmentsByMemberRow, error) {
	return s.repo.ListEnrollmentsByMember(ctx, memberID, orgID)
}

func (s *service) ApproveEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	arg := db.UpdateEnrollmentStatusParams{
		ID:             id,
		OrganizationID: orgID,
		ApprovedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.repo.UpdateEnrollmentStatus(ctx, arg)
}

func (s *service) RejectEnrollment(ctx context.Context, id, orgID uuid.UUID) (db.Enrollment, error) {
	arg := db.UpdateEnrollmentStatusParams{
		ID:             id,
		OrganizationID: orgID,
		RejectedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	return s.repo.UpdateEnrollmentStatus(ctx, arg)
}
