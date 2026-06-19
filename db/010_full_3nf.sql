-- Полная нормализация схемы до 3НФ:
-- справочники, разделение клиентов ФЛ/ЮЛ, атрибуты событий по подтипам, FK вместо «сырых» строк.

BEGIN;

-- ========== Справочники ==========

CREATE TABLE IF NOT EXISTS client_types (
  code VARCHAR(20) PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
INSERT INTO client_types (code, name) VALUES
  ('individual', 'Физическое лицо'),
  ('legal', 'Юридическое лицо')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS case_categories (
  code VARCHAR(30) PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0
);
INSERT INTO case_categories (code, name, sort_order) VALUES
  ('civil', 'Гражданское', 10),
  ('arbitration', 'Арбитраж', 20),
  ('administrative', 'Административное', 30),
  ('criminal', 'Уголовное', 40)
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS hearing_formats (
  code VARCHAR(20) PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
INSERT INTO hearing_formats (code, name) VALUES
  ('offline', 'Очно'),
  ('online', 'Онлайн')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS decision_results (
  code VARCHAR(50) PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
INSERT INTO decision_results (code, name) VALUES
  ('granted', 'Удовлетворено'),
  ('denied', 'Отказ'),
  ('partial', 'Частично')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS document_types (
  code VARCHAR(50) PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
INSERT INTO document_types (code, name) VALUES
  ('claim', 'Исковое заявление'),
  ('contract', 'Договор'),
  ('prejudice', 'Претензия'),
  ('motion', 'Ходатайство'),
  ('report', 'Отчёт'),
  ('info_request', 'Запрос'),
  ('statement', 'Заявление')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS output_formats (
  code VARCHAR(10) PRIMARY KEY,
  name VARCHAR(50) NOT NULL
);
INSERT INTO output_formats (code, name) VALUES
  ('pdf', 'PDF'),
  ('rtf', 'RTF'),
  ('docx', 'DOCX')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS notification_types (
  code VARCHAR(50) PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
INSERT INTO notification_types (code, name) VALUES
  ('new_event', 'Новое событие по делу'),
  ('pdf_ready', 'Документ сформирован'),
  ('deadline_reminder', 'Напоминание о заседании')
ON CONFLICT (code) DO NOTHING;

-- Типы из уже существующих уведомлений (демо-данные и т.п.)
INSERT INTO notification_types (code, name)
SELECT DISTINCT n.type, n.type
FROM notifications n
WHERE n.type IS NOT NULL AND TRIM(n.type) <> ''
ON CONFLICT (code) DO NOTHING;

INSERT INTO document_types (code, name)
SELECT DISTINCT t, t
FROM (
  SELECT document_type AS t FROM document_tasks
  UNION
  SELECT type AS t FROM document_templates
) s
WHERE t IS NOT NULL AND TRIM(t) <> ''
ON CONFLICT (code) DO NOTHING;

INSERT INTO case_categories (code, name, sort_order)
SELECT DISTINCT category, category, 99
FROM cases
WHERE category IS NOT NULL AND TRIM(category) <> ''
ON CONFLICT (code) DO NOTHING;

-- FK: тип клиента
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'clients_client_type_fk') THEN
    ALTER TABLE clients
      ADD CONSTRAINT clients_client_type_fk
      FOREIGN KEY (client_type) REFERENCES client_types(code);
  END IF;
END $$;

-- FK: категория дела
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'cases_category_fk') THEN
    ALTER TABLE cases
      ADD CONSTRAINT cases_category_fk
      FOREIGN KEY (category) REFERENCES case_categories(code);
  END IF;
END $$;

-- FK: типы документов
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'document_templates_type_fk') THEN
    ALTER TABLE document_templates
      ADD CONSTRAINT document_templates_type_fk
      FOREIGN KEY (type) REFERENCES document_types(code);
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'document_tasks_document_type_fk') THEN
    ALTER TABLE document_tasks
      ADD CONSTRAINT document_tasks_document_type_fk
      FOREIGN KEY (document_type) REFERENCES document_types(code);
  END IF;
END $$;

-- FK: формат выходного файла (вместо CHECK)
ALTER TABLE document_tasks DROP CONSTRAINT IF EXISTS document_tasks_output_format_chk;
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'document_tasks_output_format_fk') THEN
    ALTER TABLE document_tasks
      ADD CONSTRAINT document_tasks_output_format_fk
      FOREIGN KEY (output_format) REFERENCES output_formats(code);
  END IF;
END $$;

-- FK: тип уведомления (после синхронизации справочника)
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'notifications_type_fk') THEN
    ALTER TABLE notifications
      ADD CONSTRAINT notifications_type_fk
      FOREIGN KEY (type) REFERENCES notification_types(code);
  END IF;
EXCEPTION
  WHEN foreign_key_violation THEN
    RAISE EXCEPTION 'В notifications есть типы, отсутствующие в notification_types. Проверьте SELECT DISTINCT type FROM notifications;';
END $$;

-- ========== Клиенты: ФЛ / ЮЛ (3НФ) ==========

CREATE TABLE IF NOT EXISTS clients_individual (
  client_id BIGINT PRIMARY KEY REFERENCES clients(id) ON DELETE CASCADE,
  first_name VARCHAR(100) NOT NULL,
  last_name VARCHAR(100) NOT NULL,
  middle_name VARCHAR(100),
  passport_series VARCHAR(10),
  passport_number VARCHAR(10),
  passport_issued_by VARCHAR(255),
  passport_issue_date DATE,
  inn VARCHAR(12) UNIQUE,
  snils VARCHAR(14) UNIQUE,
  registration_address TEXT,
  birth_date DATE
);

CREATE TABLE IF NOT EXISTS clients_legal (
  client_id BIGINT PRIMARY KEY REFERENCES clients(id) ON DELETE CASCADE,
  full_name_legal VARCHAR(255) NOT NULL,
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

-- Перенос данных из монолитной clients (если колонки ещё есть)
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'clients' AND column_name = 'first_name'
  ) THEN
    INSERT INTO clients_individual (
      client_id, first_name, last_name, middle_name,
      passport_series, passport_number, passport_issued_by, passport_issue_date,
      inn, snils, registration_address, birth_date
    )
    SELECT
      id, COALESCE(first_name, ''), COALESCE(last_name, ''),
      NULLIF(TRIM(middle_name), ''),
      passport_series, passport_number, passport_issued_by, passport_issue_date,
      NULLIF(TRIM(inn), ''), NULLIF(TRIM(snils), ''),
      registration_address, birth_date
    FROM clients
    WHERE client_type = 'individual'
    ON CONFLICT (client_id) DO NOTHING;

    INSERT INTO clients_legal (
      client_id, full_name_legal, short_name_legal, inn_legal, kpp, ogrn,
      director_name, legal_address, bik, correspondent_account, settlement_account
    )
    SELECT
      id, COALESCE(full_name_legal, ''), short_name_legal,
      NULLIF(TRIM(inn_legal), ''), kpp, ogrn,
      director_name, legal_address, bik, correspondent_account, settlement_account
    FROM clients
    WHERE client_type = 'legal'
    ON CONFLICT (client_id) DO NOTHING;

    ALTER TABLE clients DROP COLUMN IF EXISTS first_name;
    ALTER TABLE clients DROP COLUMN IF EXISTS last_name;
    ALTER TABLE clients DROP COLUMN IF EXISTS middle_name;
    ALTER TABLE clients DROP COLUMN IF EXISTS passport_series;
    ALTER TABLE clients DROP COLUMN IF EXISTS passport_number;
    ALTER TABLE clients DROP COLUMN IF EXISTS passport_issued_by;
    ALTER TABLE clients DROP COLUMN IF EXISTS passport_issue_date;
    ALTER TABLE clients DROP COLUMN IF EXISTS inn;
    ALTER TABLE clients DROP COLUMN IF EXISTS snils;
    ALTER TABLE clients DROP COLUMN IF EXISTS registration_address;
    ALTER TABLE clients DROP COLUMN IF EXISTS birth_date;
    ALTER TABLE clients DROP COLUMN IF EXISTS full_name_legal;
    ALTER TABLE clients DROP COLUMN IF EXISTS short_name_legal;
    ALTER TABLE clients DROP COLUMN IF EXISTS inn_legal;
    ALTER TABLE clients DROP COLUMN IF EXISTS kpp;
    ALTER TABLE clients DROP COLUMN IF EXISTS ogrn;
    ALTER TABLE clients DROP COLUMN IF EXISTS director_name;
    ALTER TABLE clients DROP COLUMN IF EXISTS legal_address;
    ALTER TABLE clients DROP COLUMN IF EXISTS bik;
    ALTER TABLE clients DROP COLUMN IF EXISTS correspondent_account;
    ALTER TABLE clients DROP COLUMN IF EXISTS settlement_account;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_clients_individual_last_name
  ON clients_individual(last_name);
CREATE INDEX IF NOT EXISTS idx_clients_legal_full_name
  ON clients_legal(full_name_legal);

-- ========== События: атрибуты по типу (3НФ) ==========

CREATE TABLE IF NOT EXISTS event_claim_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  court_name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS event_hearing_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  hearing_date TIMESTAMP NOT NULL,
  hearing_format_code VARCHAR(20) NOT NULL REFERENCES hearing_formats(code)
);

CREATE TABLE IF NOT EXISTS event_decision_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  decision_result_code VARCHAR(50) NOT NULL REFERENCES decision_results(code)
);

CREATE TABLE IF NOT EXISTS event_payment_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  payment_amount DECIMAL(15,2) NOT NULL,
  payment_purpose TEXT
);

CREATE TABLE IF NOT EXISTS event_appeal_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  instance TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS event_writ_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  writ_number TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS event_response_details (
  event_id BIGINT PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
  from_whom TEXT NOT NULL
);

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'events' AND column_name = 'court_name'
  ) THEN
    INSERT INTO event_claim_details (event_id, court_name)
    SELECT id, court_name FROM events
    WHERE type = 'claim_filed' AND court_name IS NOT NULL AND TRIM(court_name) <> ''
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_hearing_details (event_id, hearing_date, hearing_format_code)
    SELECT id, hearing_date, COALESCE(NULLIF(TRIM(hearing_format), ''), 'offline')
    FROM events
    WHERE type = 'hearing_scheduled' AND hearing_date IS NOT NULL
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_decision_details (event_id, decision_result_code)
    SELECT id, decision_result FROM events
    WHERE type = 'decision_made' AND decision_result IS NOT NULL
      AND decision_result IN (SELECT code FROM decision_results)
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_payment_details (event_id, payment_amount, payment_purpose)
    SELECT id, payment_amount, payment_purpose FROM events
    WHERE type = 'payment' AND payment_amount IS NOT NULL
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_appeal_details (event_id, instance)
    SELECT id, instance FROM events
    WHERE type = 'appeal_filed' AND instance IS NOT NULL AND TRIM(instance) <> ''
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_writ_details (event_id, writ_number)
    SELECT id, writ_number FROM events
    WHERE type = 'writ_received' AND writ_number IS NOT NULL AND TRIM(writ_number) <> ''
    ON CONFLICT (event_id) DO NOTHING;

    INSERT INTO event_response_details (event_id, from_whom)
    SELECT id, from_whom FROM events
    WHERE type = 'response_received' AND from_whom IS NOT NULL AND TRIM(from_whom) <> ''
    ON CONFLICT (event_id) DO NOTHING;

    ALTER TABLE events DROP COLUMN IF EXISTS court_name;
    ALTER TABLE events DROP COLUMN IF EXISTS hearing_date;
    ALTER TABLE events DROP COLUMN IF EXISTS hearing_format;
    ALTER TABLE events DROP COLUMN IF EXISTS decision_result;
    ALTER TABLE events DROP COLUMN IF EXISTS payment_amount;
    ALTER TABLE events DROP COLUMN IF EXISTS payment_purpose;
    ALTER TABLE events DROP COLUMN IF EXISTS from_whom;
    ALTER TABLE events DROP COLUMN IF EXISTS instance;
    ALTER TABLE events DROP COLUMN IF EXISTS writ_number;
  END IF;
END $$;

COMMIT;
