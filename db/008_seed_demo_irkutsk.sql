-- Демо-данные: г. Иркутск, 30 дел, 17 заседаний, клиенты, хронология, оплаты (счета).
-- Пароль всех учёток: Demo2026!
-- bcrypt: $2a$10$edpW9pC9zR4st7cEIepe4urbka6zZVq7oQcNWBXIkVs.8TkjpBb/O

BEGIN;

DO $$
DECLARE
  pw TEXT := '$2a$10$edpW9pC9zR4st7cEIepe4urbka6zZVq7oQcNWBXIkVs.8TkjpBb/O';
  rid_admin BIGINT;
  rid_lawyer BIGINT;
  rid_observer BIGINT;
  lawyer_ids BIGINT[] := '{}';
  client_ids BIGINT[] := '{}';
  case_ids BIGINT[] := '{}';
  u BIGINT;
  cid BIGINT;
  cid2 BIGINT;
  case_id BIGINT;
  ev_id BIGINT;
  i INT;
  j INT;
  lid BIGINT;
  statuses TEXT[] := ARRAY[
    'new', 'new', 'new', 'new', 'new',
    'in_progress', 'in_progress', 'in_progress', 'in_progress', 'in_progress', 'in_progress', 'in_progress', 'in_progress',
    'court', 'court', 'court', 'court', 'court', 'court',
    'enforcement', 'enforcement',
    'closed', 'closed', 'closed', 'closed', 'closed', 'closed', 'closed',
    'archived', 'archived'
  ];
  titles TEXT[] := ARRAY[
    'Взыскание задолженности по договору поставки',
    'Спор о признании права собственности на квартиру',
    'Обжалование постановления ГИБДД',
    'Взыскание неустойки по договору аренды',
    'Трудовой спор: восстановление на работе',
    'Раздел совместно нажитого имущества супругов',
    'Взыскание алиментов на содержание ребёнка',
    'Оспаривание решения налогового органа',
    'Защита деловой репутации юридического лица',
    'Взыскание ущерба от залива квартиры',
    'Спор с застройщиком о сроках передачи квартиры',
    'Взыскание долга по расписке',
    'Признание сделки недействительной',
    'Спор с управляющей компанией о перерасчёте ЖКУ',
    'Взыскание страхового возмещения по ОСАГО',
    'Обжалование отказа в государственной услуге',
    'Взыскание заработной платы и компенсаций',
    'Спор о границах земельного участка',
    'Взыскание неосновательного обогащения',
    'Защита прав потребителя (некачественный товар)',
    'Иск о расторжении брака и определении места жительства ребёнка',
    'Взыскание убытков по договору подряда',
    'Спор с банком о незаконном списании средств',
    'Взыскание долга по договору займа',
    'Обжалование действий пристава-исполнителя',
    'Взыскание морального вреда',
    'Спор с работодателем о невыплате отпускных',
    'Признание права на наследство',
    'Взыскание задолженности по договору оказания услуг',
    'Арбитражный спор о взыскании пени по контракту'
  ];
  categories TEXT[] := ARRAY['civil','civil','arbitration','civil','civil','civil','civil','administrative','civil','civil','civil','civil','civil','civil','civil','administrative','civil','civil','civil','civil','civil','civil','civil','civil','civil','civil','civil','civil','civil','arbitration'];
  defendants TEXT[] := ARRAY[
    'ООО «БайкалСтрой»', 'ИП Козлов А.В.', 'ГИБДД по Иркутской области', 'ООО «Ангара-Трейд»',
    'ООО «Сибирь-Логистик»', 'Гражданин Романов С.П.', 'Гражданка Белова Н.И.', 'ИФНС № 38 по Иркутской области',
    'ООО «Медиа-Иркутск»', 'ООО «ЖилСервис»', 'ООО «ДомСтрой Иркутск»', 'Гражданин Харитонов О.Л.',
    'ООО «Восток-Инвест»', 'ООО «УК Комфорт»', 'СПАО «Ресо-Гарантия»', 'МФЦ г. Иркутска',
    'ООО «ПромСнаб»', 'Гражданин Громов В.Е.', 'ООО «ТехноСиб»', 'ООО «Маркет-Плюс»',
    'Гражданин Лазарев К.Д.', 'ООО «СтройМонтаж»', 'ПАО «Восточный банк»', 'ИП Семёнова Л.Г.',
    'ОСП по Иркутскому району', 'Гражданин Фёдоров П.А.', 'ООО «Сервис-Персонал»', 'Гражданка Шмидт Е.Р.',
    'ООО «Иркутск-Энерго»', 'ООО «СибАгро-Экспорт»'
  ];
  courts TEXT[] := ARRAY[
    'Иркутский районный суд г. Иркутска',
    'Ленинский районный суд г. Иркутска',
    'Октябрьский районный суд г. Иркутска',
    'Кировский районный суд г. Иркутска',
    'Правобережный районный суд г. Иркутска',
    'Свердловский районный суд г. Иркутска',
    'Железнодорожный районный суд г. Иркутска',
    'Иркутский областной суд',
    'Арбитражный суд Иркутской области',
    'Ангарский городской суд',
    'Судебный участок № 1 Ленинского района г. Иркутска',
    'Судебный участок № 3 Октябрьского района г. Иркутска',
    'Иркутский районный суд г. Иркутска (судебный зал № 2)',
    'Ленинский районный суд г. Иркутска (зал судебных заседаний № 4)',
    'Октябрьский районный суд г. Иркутска (зал № 1)',
    'Кировский районный суд г. Иркутска',
    'Арбитражный суд Иркутской области (зал № 305)'
  ];
  lawyer_names TEXT[] := ARRAY[
    'Петров Иван Сергеевич',
    'Соколова Анна Владимировна',
    'Кузнецов Дмитрий Алексеевич',
    'Орлова Елена Николаевна',
    'Волков Андрей Игоревич',
    'Морозова Ольга Петровна',
    'Лебедев Сергей Викторович',
    'Новикова Мария Денисовна'
  ];
  amounts NUMERIC[] := ARRAY[
    85000, 1200000, 15000, 340000, 210000, 890000, 48000, 560000,
    125000, 67000, 2100000, 95000, 430000, 28000, 175000, 0,
    390000, 150000, 720000, 45000, 0, 510000, 88000, 260000,
    120000, 100000, 145000, 3200000, 198000, 5400000
  ];
  payment_amounts NUMERIC[] := ARRAY[
    15000, 25000, 30000, 45000, 50000, 55000, 60000, 75000,
    80000, 90000, 100000, 120000, 150000, 180000, 200000,
    220000, 250000, 280000, 300000, 350000, 40000, 65000, 70000, 85000, 95000
  ];
BEGIN
  SELECT id INTO rid_admin FROM roles WHERE name = 'admin';
  SELECT id INTO rid_lawyer FROM roles WHERE name = 'lawyer';
  SELECT id INTO rid_observer FROM roles WHERE name = 'observer';

  -- Сотрудники (10)
  INSERT INTO users (email, password, full_name, phone, is_active, role_id)
  VALUES ('zwi@local.ru', pw, 'Зимин Владимир Игоревич', '+79025110001', true, rid_admin);

  FOR i IN 1..8 LOOP
    INSERT INTO users (email, password, full_name, phone, is_active, role_id)
    VALUES (
      format('lawyer%s@irk-legal.demo', i::text),
      pw,
      lawyer_names[i],
      '+7902' || lpad((5100000 + i)::text, 7, '0'),
      true,
      rid_lawyer
    )
    RETURNING id INTO u;
    lawyer_ids := array_append(lawyer_ids, u);
  END LOOP;

  INSERT INTO users (email, password, full_name, phone, is_active, role_id)
  VALUES ('observer@irk-legal.demo', pw, 'Сидоров Павел Кириллович', '+79025110099', true, rid_observer);

  -- Клиенты (32: ФЛ и ЮЛ)
  FOR i IN 1..32 LOOP
    IF i % 3 = 0 THEN
      INSERT INTO clients (
        client_type, phone, email,
        full_name_legal, short_name_legal, inn_legal, kpp, ogrn,
        director_name, legal_address
      ) VALUES (
        'legal',
        '+73952' || lpad((100000 + i)::text, 6, '0'),
        format('client%s@irk.demo', lpad(i::text, 2, '0')),
        format('ООО «Иркутск-Клиент %s»', i::text),
        format('Ирк-Кл-%s', i::text),
        lpad((3800000000 + i)::text, 12, '0'),
        lpad((380000000 + i)::text, 9, '0'),
        lpad((1023800000000 + i)::text, 13, '0'),
        format('Генеральный директор Иванов И.%s', (i % 9)::text),
        format('г. Иркутск, ул. Ленина, д. %s, офис %s', (10 + i)::text, i::text)
      )
      RETURNING id INTO cid;
    ELSE
      INSERT INTO clients (
        client_type, phone, email,
        first_name, last_name, middle_name,
        inn, snils, registration_address, birth_date
      ) VALUES (
        'individual',
        '+7902' || lpad((5200000 + i)::text, 7, '0'),
        format('client%s@irk.demo', lpad(i::text, 2, '0')),
        (ARRAY['Алексей','Мария','Дмитрий','Елена','Сергей','Ольга','Николай','Татьяна','Павел','Ирина'])[1 + (i % 10)],
        (ARRAY['Иванов','Петрова','Сидоров','Козлова','Смирнов','Васильева','Попов','Фёдорова','Михайлов','Андреева'])[1 + ((i + 3) % 10)],
        (ARRAY['Сергеевич','Александровна','Игоревич','Дмитриевна','Викторович','Петровна','Николаевич','Андреевна','Кириллович','Олеговна'])[1 + ((i + 5) % 10)],
        lpad((3800000000 + i)::text, 12, '0'),
        lpad((20000000000 + i)::text, 11, '0'),
        format('г. Иркутск, мкр. %s, д. %s, кв. %s',
          (ARRAY['Байкальский','Солнечный','Юбилейный','Молодёжный','Академический'])[1 + (i % 5)],
          (1 + i % 40)::text, (1 + i % 120)::text),
        (DATE '1975-01-01' + ((i * 137) % 12000))::date
      )
      RETURNING id INTO cid;
    END IF;
    client_ids := array_append(client_ids, cid);
  END LOOP;

  -- 30 дел
  FOR i IN 1..30 LOOP
    lid := lawyer_ids[1 + ((i - 1) % array_length(lawyer_ids, 1))];
    INSERT INTO cases (
      title, status, category, amount, defendant, lawyer_id,
      opened_at, closed_at
    ) VALUES (
      titles[i],
      statuses[i],
      categories[i],
      amounts[i],
      defendants[i],
      lid,
      CURRENT_DATE - (90 - i * 2),
      CASE WHEN statuses[i] IN ('closed', 'archived') THEN CURRENT_DATE - (10 + (i % 20)) ELSE NULL END
    )
    RETURNING id INTO case_id;
    case_ids := array_append(case_ids, case_id);

    cid := client_ids[1 + ((i - 1) % array_length(client_ids, 1))];
    INSERT INTO case_clients (case_id, client_id) VALUES (case_id, cid);
    IF i % 4 = 0 AND i < array_length(client_ids, 1) THEN
      cid2 := client_ids[1 + (i % array_length(client_ids, 1))];
      IF cid2 <> cid THEN
        INSERT INTO case_clients (case_id, client_id) VALUES (case_id, cid2)
        ON CONFLICT DO NOTHING;
      END IF;
    END IF;

    -- Базовая хронология (2–4 события на дело)
    INSERT INTO events (type, comment, event_date, case_id, created_by)
    VALUES (
      'lawyer_comment',
      'Первичная консультация, собран пакет документов по делу.',
      CURRENT_DATE - (85 - i * 2),
      case_id,
      lid
    );

    IF statuses[i] NOT IN ('new') THEN
      INSERT INTO events (type, comment, event_date, case_id, created_by)
      VALUES (
        'claim_filed',
        'Подготовлен и направлен процессуальный документ в суд / контрагенту.',
        CURRENT_DATE - (70 - i),
        case_id,
        lid
      );
    END IF;

    IF statuses[i] IN ('court', 'enforcement', 'closed', 'archived') THEN
      INSERT INTO events (type, comment, event_date, case_id, created_by, court_name)
      VALUES (
        'response_received',
        'Получен отзыв / возражения ответчика.',
        CURRENT_DATE - (45 - (i % 15)),
        case_id,
        lid,
        courts[1 + ((i - 1) % array_length(courts, 1))]
      );
    END IF;

    IF statuses[i] IN ('closed', 'archived') THEN
      INSERT INTO events (type, comment, event_date, case_id, created_by, decision_result)
      VALUES (
        'decision_made',
        'Вынесено решение суда в пользу клиента (частичное удовлетворение требований).',
        CURRENT_DATE - (25 - (i % 10)),
        case_id,
        lid,
        'partial_satisfaction'
      );
    END IF;

    IF statuses[i] = 'enforcement' THEN
      INSERT INTO events (type, comment, event_date, case_id, created_by, writ_number)
      VALUES (
        'writ_received',
        'Получен исполнительный лист, направлен в службу судебных приставов.',
        CURRENT_DATE - 12,
        case_id,
        lid,
        format('ФС № %s-%s', to_char(CURRENT_DATE, 'YY'), (10000 + i)::text)
      );
    END IF;
  END LOOP;

  -- 17 заседаний в судах г. Иркутска (разные дела)
  FOR i IN 1..17 LOOP
    case_id := case_ids[i];
    lid := (SELECT lawyer_id FROM cases WHERE id = case_id);
    INSERT INTO events (
      type, comment, event_date, case_id, created_by,
      court_name, hearing_date, hearing_format
    ) VALUES (
      'hearing_scheduled',
      format('Назначено судебное заседание по делу. Зал %s.', (i % 7) + 1),
      CURRENT_DATE + (i % 5),
      case_id,
      lid,
      courts[i],
      (CURRENT_DATE + 1 + ((i - 1) % 7))::timestamp + make_interval(hours => 9 + (i % 6), mins => (i * 7) % 60),
      CASE WHEN i % 4 = 0 THEN 'online' ELSE 'offline' END
    );
  END LOOP;

  -- Счета / оплаты (события payment) — 25 разных сумм и назначений
  FOR i IN 1..25 LOOP
    case_id := case_ids[1 + ((i * 3) % 30)];
    lid := (SELECT lawyer_id FROM cases WHERE id = case_id);
    INSERT INTO events (
      type, comment, event_date, case_id, created_by,
      payment_amount, payment_purpose
    ) VALUES (
      'payment',
      format('Оплата по счёту № ИРК-%s/2026 от %s.', (100 + i)::text, to_char(CURRENT_DATE - (i % 40), 'DD.MM.YYYY')),
      CURRENT_DATE - (35 - (i % 30)),
      case_id,
      lid,
      payment_amounts[i],
      (ARRAY[
        'Оплата юридических услуг (консультация)',
        'Аванс по договору на представительство в суде',
        'Оплата подготовки искового заявления',
        'Оплата участия в судебном заседании',
        'Оплата досудебной претензии',
        'Оплата сопровождения исполнительного производства',
        'Оплата анализа документов',
        'Оплата подготовки ходатайства',
        'Оплата представительства в арбитражном суде',
        'Оплата переговоров с контрагентом'
      ])[1 + (i % 10)]
    );
  END LOOP;

  -- Доп. события хронологии (входящие/исходящие) для разнообразия
  FOR i IN 1..15 LOOP
    case_id := case_ids[5 + i];
    lid := (SELECT lawyer_id FROM cases WHERE id = case_id);
    INSERT INTO events (type, comment, event_date, case_id, created_by)
    VALUES (
      CASE WHEN i % 2 = 0 THEN 'incoming_document' ELSE 'outgoing_document' END,
      CASE WHEN i % 2 = 0
        THEN 'Поступило письмо из суда / контрагента, зарегистрировано в деле.'
        ELSE 'Направлен ответ / ходатайство, копия приобщена к материалам.'
      END,
      CURRENT_DATE - (20 - i),
      case_id,
      lid
    );
  END LOOP;

  -- Уведомления юристам о ближайших заседаниях (по 1–2 на активных)
  FOR i IN 1..12 LOOP
  lid := lawyer_ids[1 + ((i - 1) % 8)];
    INSERT INTO notifications (type, payload, is_read, user_id)
    VALUES (
      'deadline_reminder',
      jsonb_build_object(
        'case_id', case_ids[i],
        'case_number', (SELECT number FROM cases WHERE id = case_ids[i]),
        'hearing_date', (CURRENT_DATE + 1)::text
      ),
      (i % 3 = 0),
      lid
    );
  END LOOP;

END $$;

-- Сводка после загрузки
SELECT 'users' AS entity, COUNT(*)::text AS cnt FROM users
UNION ALL SELECT 'clients', COUNT(*)::text FROM clients WHERE is_deleted = false
UNION ALL SELECT 'cases', COUNT(*)::text FROM cases WHERE is_deleted = false
UNION ALL SELECT 'hearings', COUNT(*)::text FROM events WHERE type = 'hearing_scheduled' AND is_deleted = false
UNION ALL SELECT 'payments', COUNT(*)::text FROM events WHERE type = 'payment' AND is_deleted = false
UNION ALL SELECT 'events_total', COUNT(*)::text FROM events WHERE is_deleted = false;

COMMIT;
