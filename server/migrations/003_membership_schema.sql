-- +goose Up
CREATE TYPE document_type AS ENUM ('CC', 'BI', 'PASSPORT', 'DRIVER_LICENSE');
CREATE TYPE gender AS ENUM ('MALE', 'FEMALE', 'OTHER');

CREATE TABLE members (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    yearly_id_counter INT NOT NULL DEFAULT 0,
    custom_id VARCHAR(50),
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(50),
    address TEXT,
    zip_code VARCHAR(20),
    city VARCHAR(100),
    country VARCHAR(100) DEFAULT 'Portugal',
    nif VARCHAR(20),
    document_type document_type,
    document_value VARCHAR(50),
    birthday DATE,
    place_of_birth VARCHAR(100),
    gender gender,
    occupation VARCHAR(100),
    profile_picture_url TEXT,
    gdpr_accepted_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE athletes (
    member_id UUID PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
    is_federated BOOLEAN NOT NULL DEFAULT FALSE,
    federation_id VARCHAR(100),
    is_competitor BOOLEAN NOT NULL DEFAULT FALSE,
    insurance_number VARCHAR(100),
    weight FLOAT,
    height FLOAT,
    pack_lessons_remaining INT NOT NULL DEFAULT 0,
    medical_exam_expires_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE legal_guardians (
    member_id UUID PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
    full_name VARCHAR(255) NOT NULL,
    document_type document_type,
    document_value VARCHAR(50),
    vat_number VARCHAR(20),
    relationship VARCHAR(100)
);

CREATE TABLE graduations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    member_id UUID NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    degree VARCHAR(100) NOT NULL,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Member Documents Requirement and Member Documents will be in a separate migration or combined here.
-- DATABASE.md mentions document_requirement and member_document.
-- Since the issue mentions member_documents, I'll include them.

CREATE TYPE document_scope AS ENUM ('MEMBER', 'ATHLETE', 'MODALITY');

CREATE TABLE document_requirements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id),
    modality_id UUID, -- Will link to modalities table later
    name VARCHAR(255) NOT NULL,
    description TEXT,
    scope document_scope NOT NULL DEFAULT 'MEMBER',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE member_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    member_id UUID NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    requirement_id UUID NOT NULL REFERENCES document_requirements(id),
    file_path TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_type VARCHAR(50),
    expires_at DATE,
    verified_at TIMESTAMP WITH TIME ZONE,
    rejected_at TIMESTAMP WITH TIME ZONE,
    uploaded_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    rejection_reason TEXT
);

-- +goose Down
DROP TABLE member_documents;
DROP TABLE document_requirements;
DROP TABLE graduations;
DROP TABLE legal_guardians;
DROP TABLE athletes;
DROP TABLE members;
DROP TYPE document_scope;
DROP TYPE gender;
DROP TYPE document_type;
