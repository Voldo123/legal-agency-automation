BEGIN;

-- Официальные шаблоны (единая вёрстка PDF/RTF/DOCX):
-- <to> и <from> — шапка справа; <title> — по центру; <body> — текст; <sign>, <attachments> — внизу.
-- Плейсхолдеры: {{ case.* }}, {{ form.* }}, {{ agency.* }}, {{ today }}, {{ today_long }}

INSERT INTO document_templates (name, type, content) VALUES
(
  'Исковое заявление',
  'claim',
  $claim$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>Исковое заявление</title>
<sign>{{ form.sign_name }}</sign>
<attachments>{{ form.attachments }}</attachments>

<body>

<p>{{ form.claim_text }}</p>

<p>На основании изложенного, руководствуясь ст. 131, 132 Гражданского процессуального кодекса Российской Федерации,</p>

<p><strong>ПРОШУ СУД:</strong></p>
<p>1. Взыскать с ответчика в пользу истца задолженность в размере {{ case.amount }} ({{ case.amount }}) рублей.</p>
<p>2. Взыскать с ответчика в пользу истца расходы по уплате государственной пошлины.</p>

</body>
$claim$
),
(
  'Договор',
  'contract',
  $contract$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>ДОГОВОР</title>
<sign>{{ form.sign_name }}</sign>
<body>

<p>Настоящий договор заключён между <strong>{{ agency.name }}</strong> (далее — «Исполнитель»), ИНН {{ agency.inn }}, адрес: {{ agency.address }}, и <strong>{{ case.client_summary }}</strong> (далее — «Заказчик») по делу № <strong>{{ case.number }}</strong>.</p>

<h2>1. Предмет договора</h2>
<p>{{ form.subject }}</p>

<h2>2. Сведения, используемые в договоре</h2>
<p>Ответчик / контрагент по связанному спору (при наличии сведений): {{ case.defendant }}.</p>
<p>При необходимости судебного разрешения спора указан суд: {{ form.court_name }}.</p>

<h2>3. Заключительные положения</h2>
<p>Стороны подтверждают, что ознакомлены с условиями настоящего проекта договора. Окончательная редакция подлежит согласованию и подписанию уполномоченными лицами.</p>

<p>Дата: {{ today }} ({{ today_long }})</p>
<p>От Исполнителя: ________________ / уполномоченное лицо</p>
<p>От Заказчика: ________________ / уполномоченное лицо</p>
</body>
$contract$
),
(
  'Претензия',
  'prejudice',
  $prejudice$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>ПРЕТЕНЗИЯ</title>
<sign>{{ form.sign_name }}</sign>
<attachments>{{ form.attachments }}</attachments>
<body>

<p><strong>От:</strong> {{ agency.name }}, ИНН {{ agency.inn }}, {{ agency.address }}, тел. {{ agency.phone }}, e-mail: {{ agency.email }}</p>
<p><strong>Кому:</strong> {{ case.defendant }}</p>
<p><strong>Заказчик (представляемое лицо):</strong> {{ case.client_summary }}</p>

<h2>Суть требований</h2>
<p>По делу № {{ case.number }} (открыто {{ case.opened_at }}) у {{ case.client_summary }} имеются основания для досудебного урегулирования спора.</p>
<p>{{ form.subject }}</p>

<h2>Требования</h2>
<p>1) Удовлетворить изложенные требования в разумный срок (не позднее 10 рабочих дней с даты получения настоящей претензии);</p>
<p>2) В случае отказа или безответа оставляем за собой право обращения в суд.</p>

<p>Дата: {{ today }} ({{ today_long }})</p>
<p>Подпись: ________________ / {{ case.lawyer_name }}</p>
</body>
$prejudice$
),
(
  'Ходатайство',
  'motion',
  $motion$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>ХОДАТАЙСТВО</title>
<sign>{{ form.sign_name }}</sign>
<attachments>{{ form.attachments }}</attachments>
<body>

<p>В производстве {{ form.court_name }} находится материал по делу учётного номера <strong>{{ case.number }}</strong> ({{ case.title }}).</p>

<p><strong>Заявитель / представитель:</strong> {{ case.client_summary }}</p>
<p><strong>Ответчик (при наличии):</strong> {{ case.defendant }}</p>

<h2>Просим</h2>
<p>{{ form.subject }}</p>

<p>Основания и обстоятельства изложены в материалах дела. Руководствуясь процессуальным законодательством РФ, прошу суд рассмотреть настоящее ходатайство и вынести определение о его удовлетворении.</p>

<p>Дата: {{ today }} ({{ today_long }})</p>
<p>Подпись: ________________ / {{ case.lawyer_name }}</p>
</body>
$motion$
),
(
  'О выполнении поручения (как в МВД)',
  'report',
  $report$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>О ВЫПОЛНЕНИИ ПОРУЧЕНИЯ</title>
<sign>{{ form.sign_name }}</sign>
<attachments>{{ form.attachments }}</attachments>
<body>
<p>На Ваше поручение от {{ form.request_date }} сообщаю, что:</p>
<p>1. {{ form.item1 }}</p>
<p>2. {{ form.item2 }}</p>
<p>{{ form.item3 }}</p>
</body>
$report$
),
(
  'Запрос в информационный центр',
  'info_request',
  $req$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>ЗАПРОС</title>
<sign>{{ form.sign_name }}</sign>
<body>
<p>Прошу предоставить информацию в отношении следующих лиц:</p>
<p>1. {{ form.item1 }}</p>
<p>2. {{ form.item2 }}</p>
<p>3. {{ form.item3 }}</p>
<p>4. {{ form.item4 }}</p>
<p>5. {{ form.item5 }}</p>
</body>
$req$
),
(
  'Заявление (в полицию)',
  'statement',
  $st$
<to>{{ form.to_block }}</to>
<from>{{ form.from_block }}</from>
<title>ЗАЯВЛЕНИЕ</title>
<sign>{{ form.sign_name }}</sign>
<body>
<p>{{ form.body_text }}</p>
<p>Об уголовной ответственности за заведомо ложный донос по ст. 306 УК РФ предупреждён(а).</p>
</body>
$st$
)
ON CONFLICT (name, type) DO UPDATE SET
  content = EXCLUDED.content,
  name = EXCLUDED.name,
  updated_at = NOW();

COMMIT;
