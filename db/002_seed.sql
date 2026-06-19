BEGIN;

INSERT INTO roles (name, description) VALUES
  ('admin', 'Администратор'),
  ('lawyer', 'Ведущий юрист'),
  ('observer', 'Наблюдатель')
ON CONFLICT (name) DO NOTHING;

-- Тестовый админ (пароль будет задан приложением при первом запуске, через env)
-- Здесь оставляем запись-заглушку (пароль заменить после миграции).
INSERT INTO users (email, password, full_name, phone, is_active, role_id)
SELECT
  'admin@local',
  '$2a$10$REPLACE_ME_WITH_REAL_HASH___________REPLACE_ME',
  'Администратор',
  NULL,
  true,
  r.id
FROM roles r
WHERE r.name = 'admin'
ON CONFLICT (email) DO NOTHING;

COMMIT;

