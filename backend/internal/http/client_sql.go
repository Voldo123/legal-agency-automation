package http

// Фрагменты SQL для схемы 3НФ (clients + clients_individual + clients_legal).

const sqlJoinClientSubtypes = `
LEFT JOIN clients_individual ci ON ci.client_id = c.id
LEFT JOIN clients_legal clg ON clg.client_id = c.id`

const sqlClientDisplayLabel = `CASE
  WHEN c.client_type = 'individual' THEN TRIM(COALESCE(ci.last_name,'') || ' ' || COALESCE(ci.first_name,''))
  ELSE COALESCE(clg.full_name_legal, '')
END`
