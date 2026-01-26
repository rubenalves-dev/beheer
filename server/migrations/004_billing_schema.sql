-- +goose Up
CREATE TYPE invoice_item_type AS ENUM ('SUBSCRIPTION', 'LESSON_PACK', 'PRODUCT', 'FEE');
CREATE TYPE subscription_period AS ENUM ('MONTHLY', 'ANNUITY');

CREATE TABLE modalities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    name VARCHAR(255) NOT NULL,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    name VARCHAR(255) NOT NULL,
    start_at TIMESTAMP WITH TIME ZONE NOT NULL,
    end_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE modality_prices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    season_id UUID NOT NULL REFERENCES seasons(id),
    modality_id UUID NOT NULL REFERENCES modalities(id),
    enrollment_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    annuity_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    annuity_athlete_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    medical_exam_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    monthly_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    pack_six_lessons_fee DECIMAL(10, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    member_id UUID NOT NULL REFERENCES members(id),
    modality_price_id UUID NOT NULL REFERENCES modality_prices(id),
    period subscription_period NOT NULL,
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE,
    canceled_at TIMESTAMP WITH TIME ZONE,
    paused_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    member_id UUID NOT NULL REFERENCES members(id),
    total_amount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    total_discount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    final_amount DECIMAL(10, 2) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    issued_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    paid_at TIMESTAMP WITH TIME ZONE,
    canceled_at TIMESTAMP WITH TIME ZONE,
    refunded_at TIMESTAMP WITH TIME ZONE,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE invoice_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    description VARCHAR(255) NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    tax_rate DECIMAL(5, 2) NOT NULL DEFAULT 0,
    type invoice_item_type NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Add foreign key constraint to document_requirements
ALTER TABLE document_requirements ADD CONSTRAINT fk_document_requirements_modality_id FOREIGN KEY (modality_id) REFERENCES modalities(id);

-- +goose Down
ALTER TABLE document_requirements DROP CONSTRAINT fk_document_requirements_modality_id;
DROP TABLE invoice_items;
DROP TABLE invoices;
DROP TABLE subscriptions;
DROP TABLE modality_prices;
DROP TABLE seasons;
DROP TABLE modalities;
DROP TYPE subscription_period;
DROP TYPE invoice_item_type;
