/** Подписи для кодов API (значения в запросах не меняются). */

export const CASE_STATUS = {
  new: 'Новое',
  in_progress: 'В работе',
  court: 'В суде',
  enforcement: 'Исполнение',
  closed: 'Закрыто',
  archived: 'В архиве',
}

export const CASE_CATEGORY = {
  civil: 'Гражданское',
  arbitration: 'Арбитраж',
  administrative: 'Административное',
  criminal: 'Уголовное',
}

export const ROLE = {
  admin: 'Администратор',
  lawyer: 'Юрист',
  observer: 'Наблюдатель',
}

export const DOCUMENT_TYPE = {
  claim: 'Иск',
  contract: 'Договор',
  prejudice: 'Претензия',
  motion: 'Ходатайство',
  report: 'Отчёт о выполнении поручения',
  info_request: 'Запрос сведений',
  statement: 'Заявление',
}

export const TEMPLATE_TYPE = {
  ...DOCUMENT_TYPE,
}

export const TASK_STATUS = {
  pending: 'В очереди',
  completed: 'Готово',
  failed: 'Ошибка',
}

export const API_ERROR = {
  unauthorized: 'Требуется вход в систему',
  forbidden: 'Недостаточно прав',
  validation_error: 'Проверьте заполнение полей',
  rate_limited: 'Слишком много попыток. Подождите около минуты',
  wrong_password: 'Неверный текущий пароль',
  not_found: 'Не найдено',
  conflict: 'Запись уже существует',
}

export function caseStatusLabel(code) {
  return CASE_STATUS[code] ?? code
}

export function caseCategoryLabel(code) {
  return CASE_CATEGORY[code] ?? code
}

export function roleLabel(code) {
  return ROLE[code] ?? code
}

export function documentTypeLabel(code) {
  return DOCUMENT_TYPE[code] ?? code
}

export function templateTypeLabel(code) {
  return TEMPLATE_TYPE[code] ?? code
}

export function taskStatusLabel(code) {
  return TASK_STATUS[code] ?? code
}

export function apiErrorLabel(code, fallback = 'Ошибка запроса') {
  if (!code) return fallback
  return API_ERROR[code] ?? fallback
}

export const CASE_STATUS_FILTER_OPTIONS = Object.entries(CASE_STATUS).map(([value, label]) => ({
  value,
  label,
}))

export const DOCUMENT_TYPE_OPTIONS = Object.entries(DOCUMENT_TYPE).map(([value, label]) => ({
  value,
  label,
}))

export const TEMPLATE_TYPE_OPTIONS = Object.entries(TEMPLATE_TYPE).map(([value, label]) => ({
  value,
  label,
}))

export const TASK_STATUS_OPTIONS = Object.entries(TASK_STATUS).map(([value, label]) => ({
  value,
  label,
}))

export const CASE_CATEGORY_OPTIONS = Object.entries(CASE_CATEGORY).map(([value, label]) => ({
  value,
  label,
}))

export const NOTIFICATION_TYPE = {
  pdf_ready: 'Документ готов',
  new_event: 'Новое событие',
  deadline_reminder: 'Напоминание о заседании',
}

export const NOTIFICATION_TYPE_OPTIONS = [
  { value: '', label: 'Все типы' },
  ...Object.entries(NOTIFICATION_TYPE).map(([value, label]) => ({ value, label })),
]

export const SORT_ORDER_OPTIONS = [
  { value: 'desc', label: 'Сначала новые / больше' },
  { value: 'asc', label: 'Сначала старые / меньше' },
]

export const USER_SORT_OPTIONS = [
  { value: 'full_name', label: 'ФИО' },
  { value: 'email', label: 'Почта' },
  { value: 'role', label: 'Роль' },
  { value: 'created_at', label: 'Дата создания' },
  { value: 'id', label: 'ID' },
]

export const NOTIFICATION_SORT_OPTIONS = [
  { value: 'created_at', label: 'Дата' },
  { value: 'type', label: 'Тип' },
  { value: 'id', label: 'ID' },
]

export const CASE_SORT_OPTIONS = [
  { value: 'number', label: 'Номер дела' },
  { value: 'title', label: 'Название' },
  { value: 'status', label: 'Статус' },
  { value: 'amount', label: 'Сумма' },
  { value: 'opened_at', label: 'Дата открытия' },
  { value: 'id', label: 'ID' },
]

export const CLIENT_SORT_OPTIONS = [
  { value: 'name', label: 'Наименование' },
  { value: 'created_at', label: 'Дата добавления' },
]

export const AUDIT_SORT_OPTIONS = [
  { value: 'created_at', label: 'Дата' },
  { value: 'action', label: 'Действие' },
  { value: 'user', label: 'Сотрудник' },
]

export const DOC_TASK_SORT_OPTIONS = [
  { value: 'created_at', label: 'Дата создания' },
  { value: 'status', label: 'Статус' },
  { value: 'retry_count', label: 'Повторы' },
]

export function auditActionLabel(code) {
  return AUDIT_ACTION[code] ?? code
}

export function auditObjectTypeLabel(code) {
  return AUDIT_OBJECT_TYPE[code] ?? code
}

export const AUDIT_ACTION = {
  auth_login: 'Вход в систему',
  auth_logout: 'Выход из системы',
  pdf_generate: 'Генерация PDF',
  pdf_task_retry: 'Повтор генерации документа',
  client_create: 'Создание клиента',
  client_update: 'Изменение клиента',
  client_delete: 'Удаление клиента',
  case_create: 'Создание дела',
  case_update: 'Изменение дела',
  case_status_change: 'Смена статуса дела',
  case_delete: 'Удаление дела',
  event_create: 'Добавление события',
  event_update: 'Изменение события',
  event_delete: 'Удаление события',
  file_upload: 'Загрузка файла',
  user_update: 'Изменение пользователя',
  user_toggle: 'Блокировка пользователя',
  user_reset_password_request: 'Сброс пароля',
  password_change_self: 'Смена пароля',
  template_create: 'Создание шаблона',
  template_update: 'Изменение шаблона',
  template_delete: 'Удаление шаблона',
  settings_update: 'Изменение настроек',
  staff_registration_approve: 'Одобрение регистрации',
  staff_registration_reject: 'Отклонение регистрации',
}

export const AUDIT_OBJECT_TYPE = {
  auth: 'Авторизация',
  document_task: 'Документ',
  client: 'Клиент',
  case: 'Дело',
  event: 'Событие',
  file: 'Файл',
  user: 'Пользователь',
  registration: 'Заявка на регистрацию',
  template: 'Шаблон',
  app_settings: 'Настройки',
}

export function notificationTypeLabel(code) {
  return NOTIFICATION_TYPE[code] ?? code
}
