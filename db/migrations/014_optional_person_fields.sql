-- Migration 014: Make non-name person fields optional (PostgreSQL)

ALTER TABLE persons ALTER COLUMN nickname DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN birth_date DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN email DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN tel DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN adress_first_line DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN adress_second_line DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN zip_code DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN city DROP NOT NULL;
ALTER TABLE persons ALTER COLUMN country DROP NOT NULL;

-- Supprimer la contrainte d'unicité stricte si elle rejetait les emails vides multiples
ALTER TABLE persons DROP CONSTRAINT IF EXISTS persons_email_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';
