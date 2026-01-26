-- +goose Up
CREATE TABLE weight_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    modality_id UUID NOT NULL REFERENCES modalities(id),
    name VARCHAR(100) NOT NULL,
    min_weight FLOAT NOT NULL,
    max_weight FLOAT NOT NULL,
    gender gender NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE weight_categories;
