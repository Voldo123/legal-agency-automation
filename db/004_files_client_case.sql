BEGIN;

ALTER TABLE files
  ADD COLUMN IF NOT EXISTS client_id BIGINT REFERENCES clients(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS case_id BIGINT REFERENCES cases(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_files_client_id ON files(client_id) WHERE client_id IS NOT NULL AND is_deleted = false;
CREATE INDEX IF NOT EXISTS idx_files_case_id ON files(case_id) WHERE case_id IS NOT NULL AND is_deleted = false;

COMMIT;
