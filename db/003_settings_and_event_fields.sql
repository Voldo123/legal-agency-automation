-- Настройки агентства + доп. поля событий по ТЗ (response/appeal/writ)

BEGIN;

CREATE TABLE IF NOT EXISTS app_settings (
  id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  agency_name VARCHAR(255) NOT NULL DEFAULT 'ООО «Юридическое агентство»',
  agency_inn VARCHAR(12) NOT NULL DEFAULT '770000000000',
  agency_address TEXT NOT NULL DEFAULT 'г. Москва, ул. Тверская, д. 1',
  agency_phone VARCHAR(30) NOT NULL DEFAULT '+7 (495) 123-45-67',
  agency_email VARCHAR(255) NOT NULL DEFAULT 'info@legal.ru',
  pdf_font_path VARCHAR(255) NOT NULL DEFAULT 'DejaVuSans.ttf',
  pdf_margin_left_mm NUMERIC(6, 2) NOT NULL DEFAULT 25,
  pdf_margin_right_mm NUMERIC(6, 2) NOT NULL DEFAULT 15,
  pdf_margin_top_mm NUMERIC(6, 2) NOT NULL DEFAULT 20,
  pdf_margin_bottom_mm NUMERIC(6, 2) NOT NULL DEFAULT 20,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO app_settings (id) VALUES (1)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE events
  ADD COLUMN IF NOT EXISTS from_whom TEXT,
  ADD COLUMN IF NOT EXISTS instance TEXT,
  ADD COLUMN IF NOT EXISTS writ_number TEXT;

COMMIT;
