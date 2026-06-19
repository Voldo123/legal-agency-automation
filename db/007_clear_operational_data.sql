-- Удаление клиентов, дел, сотрудников и связанных данных.
-- Не трогает: roles, document_templates, app_settings.

BEGIN;

TRUNCATE TABLE
  notifications,
  audit_logs,
  document_tasks,
  event_files,
  events,
  files,
  case_clients,
  cases,
  clients,
  users
RESTART IDENTITY CASCADE;

COMMIT;
