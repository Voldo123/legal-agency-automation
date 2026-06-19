package audit

// ActionLabel — человекочитаемое название действия для журнала.
func ActionLabel(code string) string {
	labels := map[string]string{
		"auth_login":                  "Вход в систему",
		"auth_logout":                 "Выход из системы",
		"pdf_generate":                "Генерация PDF",
		"pdf_task_retry":              "Повтор генерации документа",
		"client_create":               "Создание клиента",
		"client_update":               "Изменение клиента",
		"client_delete":               "Удаление клиента",
		"case_create":                 "Создание дела",
		"case_update":                 "Изменение дела",
		"case_status_change":          "Смена статуса дела",
		"case_delete":                 "Удаление дела",
		"event_create":                "Добавление события",
		"event_update":                "Изменение события",
		"event_delete":                "Удаление события",
		"file_upload":                 "Загрузка файла",
		"user_update":                 "Изменение пользователя",
		"user_toggle":                 "Блокировка пользователя",
		"user_reset_password_request": "Сброс пароля",
		"password_change_self":        "Смена пароля",
		"template_create":             "Создание шаблона",
		"template_update":             "Изменение шаблона",
		"template_delete":             "Удаление шаблона",
		"settings_update":             "Изменение настроек",
		"staff_registration_approve":  "Одобрение регистрации",
		"staff_registration_reject":   "Отклонение регистрации",
	}
	if l, ok := labels[code]; ok {
		return l
	}
	return code
}

// ObjectTypeLabel — человекочитаемый тип объекта для журнала.
func ObjectTypeLabel(code string) string {
	labels := map[string]string{
		"auth":           "Авторизация",
		"document_task":  "Документ",
		"client":         "Клиент",
		"case":           "Дело",
		"event":          "Событие",
		"file":           "Файл",
		"user":           "Пользователь",
		"registration":   "Заявка на регистрацию",
		"template":       "Шаблон",
		"app_settings":   "Настройки",
	}
	if l, ok := labels[code]; ok {
		return l
	}
	return code
}
