-- PostgreSQL 15+
-- Схема по ТЗ + уточнения из SPEC.md (soft delete и авторизационная раздача файлов)

BEGIN;

-- 1) roles
CREATE TABLE roles (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(50) NOT NULL UNIQUE,
  description TEXT
);

-- 2) users
CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,
  full_name VARCHAR(255) NOT NULL,
  phone VARCHAR(20),
  is_active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  role_id BIGINT NOT NULL REFERENCES roles(id)
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role_id ON users(role_id);
CREATE INDEX idx_users_is_active ON users(is_active);

-- 3) clients
CREATE TABLE clients (
  id BIGSERIAL PRIMARY KEY,
  client_type VARCHAR(20) NOT NULL, -- individual|legal
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  is_deleted BOOLEAN NOT NULL DEFAULT false,
  deleted_at TIMESTAMP,

  phone VARCHAR(20),
  email VARCHAR(255),

  -- поля физ.лица
  first_name VARCHAR(100),
  last_name VARCHAR(100),
  middle_name VARCHAR(100),
  passport_series VARCHAR(10),
  passport_number VARCHAR(10),
  passport_issued_by VARCHAR(255),
  passport_issue_date DATE,
  inn VARCHAR(12) UNIQUE,
  snils VARCHAR(14) UNIQUE,
  registration_address TEXT,
  birth_date DATE,

  -- поля юр.лица
  full_name_legal VARCHAR(255),
  short_name_legal VARCHAR(100),
  inn_legal VARCHAR(12) UNIQUE,
  kpp VARCHAR(9),
  ogrn VARCHAR(15),
  director_name VARCHAR(255),
  legal_address TEXT,
  bik VARCHAR(9),
  correspondent_account VARCHAR(20),
  settlement_account VARCHAR(20)
);

CREATE INDEX idx_clients_type ON clients(client_type);
CREATE INDEX idx_clients_last_name ON clients(last_name)
  WHERE client_type = 'individual' AND is_deleted = false;
CREATE INDEX idx_clients_full_name_legal ON clients(full_name_legal)
  WHERE client_type = 'legal' AND is_deleted = false;
CREATE INDEX idx_clients_inn ON clients(inn) WHERE inn IS NOT NULL AND is_deleted = false;
CREATE INDEX idx_clients_inn_legal ON clients(inn_legal) WHERE inn_legal IS NOT NULL AND is_deleted = false;

-- 4) cases
CREATE TABLE cases (
  id BIGSERIAL PRIMARY KEY,
  number VARCHAR(20) UNIQUE,
  title VARCHAR(255) NOT NULL,
  status VARCHAR(30) NOT NULL DEFAULT 'new',
  category VARCHAR(30),
  amount DECIMAL(15,2) DEFAULT 0,
  defendant TEXT,
  opened_at DATE NOT NULL DEFAULT CURRENT_DATE,
  closed_at DATE,
  lawyer_id BIGINT NOT NULL REFERENCES users(id),
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  is_deleted BOOLEAN NOT NULL DEFAULT false,
  deleted_at TIMESTAMP
);

CREATE INDEX idx_cases_lawyer_id ON cases(lawyer_id);
CREATE INDEX idx_cases_status ON cases(status);
CREATE INDEX idx_cases_number ON cases(number);
CREATE INDEX idx_cases_opened_at ON cases(opened_at);

-- 5) case_clients (чистая связка)
CREATE TABLE case_clients (
  case_id BIGINT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  client_id BIGINT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  PRIMARY KEY (case_id, client_id)
);

-- 6) events
CREATE TABLE events (
  id BIGSERIAL PRIMARY KEY,
  type VARCHAR(50) NOT NULL,
  comment TEXT NOT NULL,
  event_date DATE NOT NULL DEFAULT CURRENT_DATE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  case_id BIGINT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  created_by BIGINT NOT NULL REFERENCES users(id),

  court_name TEXT,
  hearing_date TIMESTAMP,
  hearing_format VARCHAR(20),
  decision_result VARCHAR(50),
  payment_amount DECIMAL(15,2),
  payment_purpose TEXT,

  is_deleted BOOLEAN NOT NULL DEFAULT false,
  deleted_at TIMESTAMP
);

CREATE INDEX idx_events_case_id ON events(case_id);
CREATE INDEX idx_events_created_by ON events(created_by);
CREATE INDEX idx_events_event_date ON events(event_date);
CREATE INDEX idx_events_type ON events(type);

-- 7) files
CREATE TABLE files (
  id BIGSERIAL PRIMARY KEY,
  file_name VARCHAR(255) NOT NULL,
  file_path TEXT NOT NULL,
  file_size BIGINT NOT NULL,
  mime_type VARCHAR(100) NOT NULL,
  uploaded_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  uploaded_by BIGINT NOT NULL REFERENCES users(id),
  is_deleted BOOLEAN NOT NULL DEFAULT false,
  deleted_at TIMESTAMP
);

-- 8) event_files
CREATE TABLE event_files (
  id BIGSERIAL PRIMARY KEY,
  event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  file_id BIGINT NOT NULL REFERENCES files(id) ON DELETE CASCADE,
  UNIQUE(event_id, file_id)
);

-- 9) document_tasks
CREATE TABLE document_tasks (
  id BIGSERIAL PRIMARY KEY,
  task_id UUID NOT NULL UNIQUE,
  document_type VARCHAR(50) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  context_json JSONB NOT NULL,
  file_url TEXT,
  error_message TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  completed_at TIMESTAMP,
  retry_count INT NOT NULL DEFAULT 0,
  user_id BIGINT NOT NULL REFERENCES users(id),
  case_id BIGINT REFERENCES cases(id) ON DELETE SET NULL
);

CREATE INDEX idx_document_tasks_task_id ON document_tasks(task_id);
CREATE INDEX idx_document_tasks_status ON document_tasks(status);
CREATE INDEX idx_document_tasks_user_id ON document_tasks(user_id);

-- 10) document_templates
CREATE TABLE document_templates (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  type VARCHAR(50) NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  is_deleted BOOLEAN NOT NULL DEFAULT false,
  deleted_at TIMESTAMP,
  UNIQUE(name, type)
);

-- 11) audit_logs
CREATE TABLE audit_logs (
  id BIGSERIAL PRIMARY KEY,
  action VARCHAR(100) NOT NULL,
  object_type VARCHAR(50) NOT NULL,
  object_id VARCHAR(50),
  ip_address INET,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  user_id BIGINT REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

-- 12) notifications
CREATE TABLE notifications (
  id BIGSERIAL PRIMARY KEY,
  type VARCHAR(50) NOT NULL,
  payload JSONB NOT NULL,
  is_read BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);

-- ========== ТРИГГЕРЫ ==========

-- Генерация номера дела: ГГГГ-XXXXX
CREATE OR REPLACE FUNCTION generate_case_number()
RETURNS TRIGGER AS $$
DECLARE
  next_num INT;
  current_year TEXT;
BEGIN
  current_year := to_char(CURRENT_DATE, 'YYYY');
  SELECT COALESCE(MAX(CAST(substring(number FROM 6) AS INT)), 0) + 1 INTO next_num
  FROM cases
  WHERE number LIKE current_year || '-%';
  NEW.number := current_year || '-' || LPAD(next_num::TEXT, 5, '0');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_generate_case_number
  BEFORE INSERT ON cases
  FOR EACH ROW
  WHEN (NEW.number IS NULL)
  EXECUTE FUNCTION generate_case_number();

-- updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_clients_updated_at
  BEFORE UPDATE ON clients
  FOR EACH ROW
  EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_cases_updated_at
  BEFORE UPDATE ON cases
  FOR EACH ROW
  EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_document_templates_updated_at
  BEFORE UPDATE ON document_templates
  FOR EACH ROW
  EXECUTE FUNCTION update_updated_at_column();

COMMIT;

