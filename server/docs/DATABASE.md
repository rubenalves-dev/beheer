# 🗄️ DATABASE.md

## 1. SaaS Multi-Tenancy Strategy

To support multiple clubs/associations on a single instance:

- **Organization Isolation:** Every core table (Member, Enrollment, Modality, etc.) contains an `organization_id`.
- **Global Filters:** All `sqlc` queries must include `WHERE organization_id = $1` to prevent data leakage between different sports clubs.

---

## 2. Core Entities & Schema

### Organizations (The SaaS Root)

| Column | Type        | Description                         |
| ------ | ----------- | ----------------------------------- |
| `id`   | `UUID (PK)` | Unique ID for the Club/Association. |
| `name` | `VARCHAR`   | Official name of the entity.        |
| `slug` | `VARCHAR`   | URL-friendly identifier.            |

### ER Diagram

```mermaid
erDiagram
    Member ||--o| Athlete : "is a"
    Member ||--o| LegalGuardian : "has (if minor)"
    Member ||--o| Graduation : "achieves"
    Member ||--o{ MemberDocument : "submits"
    Member ||--o{ Enrollment : "registers for"
    Member ||--o{ Combat : "participates in"
    Member ||--o{ Invoice : "receives"
    Member ||--o{ Subscription : "subscribes"

    Invoice ||--|{ InvoiceItem : "contains"
    Subscription ||--o{ InvoiceItem : "generated"

    MemberDocument }|--|| DocumentRequirement : "fulfills"

    Modality ||--o{ Enrollment : "has"
    Modality ||--o{ WeightCategory : "defines"
    Modality ||--o{ DocumentRequirement : "requires"
    Modality ||--o{ ModalityPrice : "costs"

    Season ||--o{ ModalityPrice : "applies to"
    ModalityPrice ||--o{ Subscription : "defines price for"

    Member {
        uuid id PK
        uuid organization_id FK
        int yearly_id_counter
        string custom_id
        string full_name
        string email
        string phone
        string address
        string zip_code
        string city
        string country
        string nif
        string document_type
        string document_value
        date birthday
        string place_of_birth
        string gender
        string occupation
        string profile_picture_url
        datetime gdpr_accepted_at
        datetime created_at
        datetime updated_at
        datetime archived_at
    }

    Athlete {
        uuid member_id FK
        boolean is_federated
        string federation_id
        boolean is_competitor
        string insurance_number
        float weight
        float height
        int pack_lessons_remaining
        datetime medical_exam_expires_at
    }

    LegalGuardian {
        uuid member_id FK
        string full_name
        string document_type
        string document_value
        string vat_number
        string relationship
    }

    Graduation {
        uuid id PK
        uuid member_id FK
        date date
        string degree
        string notes
    }

    DocumentRequirement {
        uuid id PK
        uuid organization_id FK
        uuid modality_id FK "nullable"
        string name
        string description
        string scope "MEMBER, ATHLETE, MODALITY"
    }

    MemberDocument {
        uuid id PK
        uuid member_id FK
        uuid requirement_id FK
        string file_path
        string file_name
        string file_type
        date expires_at
        datetime verified_at
        datetime rejected_at
        datetime uploaded_at
        string rejection_reason
    }

    Invoice {
        uuid id PK
        uuid organization_id FK
        uuid member_id FK
        float total_amount
        float total_discount
        float final_amount
        string currency
        datetime issued_at
        datetime due_date
        datetime paid_at
        datetime canceled_at
        datetime refunded_at
        string notes
    }

    InvoiceItem {
        uuid id PK
        uuid invoice_id FK
        string description
        float amount
        int quantity
        float tax_rate
        string type "SUBSCRIPTION, LESSON_PACK, PRODUCT, FEE, ETC"
    }

    Subscription {
        uuid id PK
        uuid organization_id FK
        uuid member_id FK
        uuid modality_price_id FK
        string period "MONTHLY, ANNUITY"
        datetime start_date
        datetime end_date
        datetime canceled_at
        datetime paused_at
    }

    Enrollment {
        uuid id PK
        uuid member_id FK
        uuid modality_id FK
        uuid season_id FK
        datetime enrolled_at
        datetime approved_at
        datetime rejected_at
        datetime created_at
    }

    Modality {
        uuid id PK
        string name
        string notes
    }

    WeightCategory {
        uuid id PK
        uuid modality_id FK
        string name
        float min_weight
        float max_weight
        string gender
    }

    ModalityPrice {
        uuid id PK
        uuid season_id FK
        uuid modality_id FK
        float enrollment_fee
        float annuity_fee
        float annuity_athlete_fee
        float medical_exam_fee
        float monthly_fee
        float pack_six_lessons_fee
    }

    Season {
        uuid id PK
        string name
        datetime start_at
        datetime end_at
    }

    Combat {
        uuid id PK
        uuid member_id FK
        date date
        string adversary
        string event
        string modality_category
        string result
    }
```

---

## 3. Enumerated Types (Postgres Enums)

We use Postgres Native Enums for type safety, but we prefer **dates** for managing states (State Pattern).

- **`document_type`**: `CC`, `BI`, `PASSPORT`, `DRIVER_LICENSE`
- **`scope`**: `MEMBER` (all members), `ATHLETE` (all athletes), `MODALITY` (specific to a modality)
- **`invoice_item_type`**: `SUBSCRIPTION`, `LESSON_PACK`, `PRODUCT`, `FEE`
- **`subscription_period`**: `MONTHLY`, `ANNUITY`
- **`gender`**: `MALE`, `FEMALE`, `OTHER`

---

## 4. Normalization of "Owned" Objects

Since `Address` and `IdDocument` are marked as "owned," we want them to be a seperated struct embebed in another structs (for reusability), but beign flatten on the database tables.

---

## 5. Required SaaS Infrastructure Tables

To make this a functional product, I have added these necessary tables not mentioned in your list:

| Table                    | Purpose                                                            |
| ------------------------ | ------------------------------------------------------------------ |
| **`users`**              | The administrative staff who log in to manage the organization.    |
| **`organization_users`** | A junction table to allow a staff member to manage multiple clubs. |
| **`audit_logs`**         | Tracks who changed member data (crucial for GDPR compliance).      |

---

## 6. SQLC Optimization Snippet

When creating your queries for `sqlc`, use the following pattern to handle the optional `Athlete` profile:

```sql
-- name: GetMemberFullProfile :one
SELECT * FROM members m
LEFT JOIN athletes a ON m.id = a.member_id
WHERE m.id = $1 AND m.organization_id = $2;
```
