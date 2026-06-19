-- Регистрация сотрудников, справочники (3НФ), форматы документов, вложения к событиям

BEGIN;

-- Справочник статусов дела (3НФ: название статуса не дублируется в cases)
CREATE TABLE IF NOT EXISTS case_statuses (
  code VARCHAR(30) PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0
);

INSERT INTO case_statuses (code, name, sort_order) VALUES
  ('new', 'Новое', 10),
  ('in_progress', 'В работе', 20),
  ('court', 'В суде', 30),
  ('enforcement', 'Исполнение', 40),
  ('closed', 'Закрыто', 50),
  ('archived', 'В архиве', 60)
ON CONFLICT (code) DO NOTHING;

-- Справочник типов событий
CREATE TABLE IF NOT EXISTS event_types (
  code VARCHAR(50) PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  requires_attachment BOOLEAN NOT NULL DEFAULT false,
  workflow_order INT NOT NULL DEFAULT 0
);

INSERT INTO event_types (code, name, requires_attachment, workflow_order) VALUES
  ('claim_filed', 'Иск подан', true, 10),
  ('response_received', 'Ответ получен', true, 20),
  ('hearing_scheduled', 'Заседание', false, 30),
  ('decision_made', 'Решение суда', true, 40),
  ('appeal_filed', 'Апелляция', true, 50),
  ('writ_received', 'Исполнительный лист', true, 60),
  ('payment', 'Оплата', false, 70),
  ('incoming_document', 'Входящий документ', true, 80),
  ('outgoing_document', 'Исходящий документ', true, 90),
  ('lawyer_comment', 'Комментарий', false, 100)
ON CONFLICT (code) DO UPDATE SET
  name = EXCLUDED.name,
  requires_attachment = EXCLUDED.requires_attachment,
  workflow_order = EXCLUDED.workflow_order;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'cases_status_fk'
  ) THEN
    ALTER TABLE cases
      ADD CONSTRAINT cases_status_fk
      FOREIGN KEY (status) REFERENCES case_statuses(code);
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'events_type_fk'
  ) THEN
    ALTER TABLE events
      ADD CONSTRAINT events_type_fk
      FOREIGN KEY (type) REFERENCES event_types(code);
  END IF;
END $$;

-- Ожидающие регистрации (3НФ: данные до создания users)
CREATE TABLE IF NOT EXISTS staff_registrations (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  full_name VARCHAR(255) NOT NULL,
  phone VARCHAR(20),
  verification_code VARCHAR(6) NOT NULL,
  verification_sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  email_verified_at TIMESTAMP,
  hr_approved_at TIMESTAMP,
  user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_staff_reg_email_verified
  ON staff_registrations(email_verified_at) WHERE hr_approved_at IS NULL;

-- Формат выходного файла задачи документа
ALTER TABLE document_tasks
  ADD COLUMN IF NOT EXISTS output_format VARCHAR(10) NOT NULL DEFAULT 'pdf';

ALTER TABLE document_tasks
  ADD CONSTRAINT document_tasks_output_format_chk
  CHECK (output_format IN ('pdf', 'rtf', 'docx'));

-- Связь события с сгенерированным документом (task_id)
ALTER TABLE events
  ADD COLUMN IF NOT EXISTS source_document_task_id UUID;

COMMIT;
