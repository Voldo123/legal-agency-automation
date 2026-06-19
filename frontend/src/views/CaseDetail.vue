<template>
  <div v-loading="loading">
    <el-empty v-if="!loading && !cs" description="Не удалось открыть дело">
      <el-button type="primary" @click="$router.push('/cases')">К списку дел</el-button>
    </el-empty>
    <template v-else-if="cs">
      <el-page-header @back="$router.push('/cases')" :content="`Дело ${cs.number}`" />
      <el-alert v-if="!canWrite" type="info" :closable="false" show-icon class="read-only-hint">
        Режим просмотра — редактирование, события, файлы и PDF недоступны.
      </el-alert>
      <el-card class="card">
        <div class="head-row">
          <div>
            <div class="muted">Статус</div>
            <el-select
              v-model="statusDraft"
              :disabled="!canWrite || !canChangeStatus"
              style="width: 200px"
              @change="openStatusDlg"
            >
              <el-option v-for="o in statusOptions" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>
          <div class="grow">
            <div class="muted">Название</div>
            <el-input v-model="edit.title" :disabled="!canWrite || !editing" />
          </div>
          <div>
            <el-button v-if="canWrite && !editing" @click="editing = true">Редактировать</el-button>
            <el-button v-if="canWrite && editing" type="success" @click="saveCase">Сохранить</el-button>
            <el-button v-if="canWrite && editing" @click="editing = false; hydrateEdit()">Отмена</el-button>
            <el-button v-if="canWrite" type="primary" @click="openPdfDialog">Сформировать документ</el-button>
          </div>
        </div>
        <div v-if="cs.lawyer_former" class="former">Бывший сотрудник: {{ cs.lawyer_name }}</div>
        <div class="muted">Юрист: {{ cs.lawyer_name }}</div>
        <div v-if="auth.isAdmin" class="lawyer-edit">
          <span class="muted">Сменить юриста:</span>
          <el-select v-model="edit.lawyer_id" :disabled="!canWrite" style="width: 260px" filterable>
            <el-option v-for="u in lawyers" :key="u.id" :value="u.id" :label="u.full_name" />
          </el-select>
        </div>
        <el-descriptions :column="2" border class="mt">
          <el-descriptions-item label="Клиенты">
            <div class="tags">
              <el-tag v-for="cl in cs.clients" :key="cl.id" style="margin: 2px">
                {{ cl.client_type === 'legal' ? cl.full_name_legal : `${cl.last_name} ${cl.first_name}` }}
              </el-tag>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="Дата открытия">{{ cs.opened_at }}</el-descriptions-item>
          <el-descriptions-item label="Сумма">
            <el-input-number v-model="edit.amount" :disabled="!canWrite || !editing" />
          </el-descriptions-item>
          <el-descriptions-item label="Категория">
            <el-select v-model="edit.category" :disabled="!canWrite || !editing" clearable style="width: 100%">
              <el-option v-for="c in categoryOptions" :key="c.value" :label="c.label" :value="c.value" />
            </el-select>
          </el-descriptions-item>
          <el-descriptions-item label="Ответчик" :span="2">
            <el-input v-model="edit.defendant" :disabled="!canWrite || !editing" type="textarea" />
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card v-if="workflowStages.length" class="card">
        <template #header>Документооборот по делу</template>
        <div class="workflow-track">
          <div
            v-for="(st, idx) in workflowStages"
            :key="st.code"
            class="workflow-row"
            :class="{ 'workflow-row--done': st.events_count > 0 }"
          >
            <div class="workflow-marker">
              <span class="workflow-dot">{{ idx + 1 }}</span>
              <span v-if="idx < workflowStages.length - 1" class="workflow-line" aria-hidden="true" />
            </div>
            <div class="workflow-body">
              <div class="workflow-title-row">
                <span class="workflow-title">{{ st.name }}</span>
                <el-tag :type="st.events_count ? 'success' : 'info'" size="small" effect="plain">
                  {{ st.status_label }}
                </el-tag>
              </div>
              <p v-if="st.last_comment" class="workflow-comment">{{ st.last_comment }}</p>
            </div>
          </div>
        </div>
      </el-card>

      <el-card class="card">
        <template #header>Хронология</template>
        <div v-if="canWrite" class="mb ev-actions">
          <el-button type="primary" @click="openEvDlg">+ Событие</el-button>
          <el-button v-if="lastGeneratedDoc?.task_id" @click="openEvDlgForClaim">Иск подан (с документом)</el-button>
        </div>
        <Timeline :events="events" />
        <el-pagination
          v-if="evTotal > evLimit"
          v-model:current-page="evPage"
          :total="evTotal"
          :page-size="evLimit"
          small
          class="pager"
          @current-change="loadEvents"
        />
      </el-card>

      <el-card class="card">
        <template #header>Файлы дела</template>
        <FileUploader v-if="canWrite" @file="uploadCaseFile" />
        <el-table :data="caseFiles" size="small" class="mt">
          <el-table-column prop="file_name" label="Файл" />
          <el-table-column width="120">
            <template #default="{ row }">
              <el-link type="primary" @click="downloadFile(row.download_url, row.file_name)">Скачать</el-link>
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card v-if="caseDocuments.length" class="card">
        <template #header>Сформированные документы</template>
        <el-table :data="caseDocuments" size="small">
          <el-table-column label="Документ">
            <template #default="{ row }">{{ docLabel(row) }}</template>
          </el-table-column>
          <el-table-column prop="completed_at" label="Дата" width="200" />
          <el-table-column width="120">
            <template #default="{ row }">
              <el-link type="primary" @click="downloadGeneratedDoc(row)">Скачать</el-link>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <Modal v-model="statusDlg" title="Смена статуса" width="480px">
      <el-input v-model="statusComment" type="textarea" rows="4" placeholder="Комментарий к смене статуса (обязательно)" />
      <template #footer>
        <el-button @click="cancelStatus">Отмена</el-button>
        <el-button type="primary" @click="applyStatus">Применить</el-button>
      </template>
    </Modal>

    <Modal v-model="evDlg" title="Новое событие" width="560px">
      <el-form label-width="160px">
        <el-form-item label="Тип">
          <el-select v-model="evForm.type" style="width: 100%">
            <el-option v-for="t in evTypes" :key="t.v" :label="t.l" :value="t.v" />
          </el-select>
        </el-form-item>
        <el-form-item label="Комментарий">
          <el-input v-model="evForm.comment" type="textarea" />
        </el-form-item>
        <el-form-item label="Дата">
          <el-date-picker v-model="evForm.event_date" value-format="YYYY-MM-DD" style="width: 100%" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'hearing_scheduled'" label="Дата заседания">
          <el-date-picker v-model="evForm.hearing_date" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss" style="width: 100%" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'hearing_scheduled'" label="Формат">
          <el-select v-model="evForm.hearing_format" style="width: 100%">
            <el-option label="Очно" value="offline" />
            <el-option label="Онлайн" value="online" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="evForm.type === 'claim_filed'" label="Суд">
          <el-input v-model="evForm.court_name" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'response_received'" label="От кого">
          <el-input v-model="evForm.from_whom" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'decision_made'" label="Результат">
          <el-select v-model="evForm.decision_result" style="width: 100%">
            <el-option label="Удовлетворено" value="granted" />
            <el-option label="Отказ" value="denied" />
            <el-option label="Частично" value="partial" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="evForm.type === 'appeal_filed'" label="Инстанция">
          <el-input v-model="evForm.instance" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'writ_received'" label="Номер ИЛ">
          <el-input v-model="evForm.writ_number" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'payment'" label="Сумма">
          <el-input-number v-model="evForm.payment_amount" style="width: 100%" />
        </el-form-item>
        <el-form-item v-if="evForm.type === 'payment'" label="Назначение">
          <el-input v-model="evForm.payment_purpose" />
        </el-form-item>
        <el-alert
          v-if="eventNeedsAttachment"
          type="warning"
          :closable="false"
          show-icon
          class="ev-attach-hint"
          title="К этой записи нужно прикрепить документ (иск, ответ, входящий/исходящий и т.д.)"
        />
        <el-form-item v-if="eventNeedsAttachment" label="Документ по делу">
          <el-select
            v-model="evForm.source_document_task_id"
            clearable
            filterable
            placeholder="Выберите сгенерированный документ"
            style="width: 100%"
            @change="evPendingFiles = []"
          >
            <el-option
              v-for="d in filteredCaseDocuments"
              :key="d.task_id"
              :label="docLabel(d)"
              :value="d.task_id"
            />
          </el-select>
          <div v-if="!filteredCaseDocuments.length" class="muted small">
            Сначала сформируйте документ по делу (кнопка выше) или загрузите файл ниже.
          </div>
        </el-form-item>
        <el-form-item v-if="eventNeedsAttachment" label="Или загрузить файл">
          <FileUploader @file="onEventFileUpload" />
          <div v-if="evPendingFiles.length" class="muted small">
            Файл: {{ evPendingFiles[0]?.name }}
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="evDlg = false">Отмена</el-button>
        <el-button type="primary" @click="saveEvent">Добавить</el-button>
      </template>
    </Modal>

    <Modal v-model="pdfOpen" title="Формирование документа" width="520px">
      <el-form label-width="160px">
        <el-form-item label="Тип документа">
          <el-select v-model="pdfForm.document_type" style="width: 100%">
            <el-option v-for="d in documentTypeOptions" :key="d.value" :label="d.label" :value="d.value" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="showOfficialFields" label="Суд (шапка справа)">
          <el-input
            v-model="pdfForm.form_data.court_name"
            placeholder="Тверской районный суд города Москвы"
            @input="syncCourtToBlock"
          />
        </el-form-item>
        <el-form-item v-if="showOfficialFields" label="Шапка: кому (справа)">
          <el-input
            v-model="pdfForm.form_data.to_block"
            type="textarea"
            :rows="3"
            placeholder="В Тверской районный суд города Москвы"
          />
        </el-form-item>
        <el-form-item v-if="showOfficialFields" label="Шапка: стороны (справа)">
          <el-input
            v-model="pdfForm.form_data.from_block"
            type="textarea"
            :rows="6"
            placeholder="Истец: ФИО, адрес, тел.&#10;Ответчик: ..."
          />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'claim'" label="Обстоятельства иска">
          <el-input
            v-model="pdfForm.form_data.claim_text"
            type="textarea"
            :rows="6"
            placeholder="Изложите фактические обстоятельства и правовые основания"
          />
        </el-form-item>
        <el-form-item v-if="showPdfExtra" label="Доп. поля">
          <el-input v-model="pdfForm.form_data.subject" placeholder="Предмет / описание" type="textarea" />
          <el-input v-model="pdfForm.form_data.court_name" placeholder="Суд" class="mt2" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'report'" label="Дата поручения">
          <el-input v-model="pdfForm.form_data.request_date" placeholder="Например: 06.09.2024" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'report'" label="Пункт 1">
          <el-input v-model="pdfForm.form_data.item1" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'report'" label="Пункт 2">
          <el-input v-model="pdfForm.form_data.item2" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'report'" label="Пункт 3 (необязательно)">
          <el-input v-model="pdfForm.form_data.item3" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'info_request'" label="Список (пункты 1–5)">
          <el-input v-model="pdfForm.form_data.item1" placeholder="1) ФИО, дата рождения" class="mt2" />
          <el-input v-model="pdfForm.form_data.item2" placeholder="2) ..." class="mt2" />
          <el-input v-model="pdfForm.form_data.item3" placeholder="3) ..." class="mt2" />
          <el-input v-model="pdfForm.form_data.item4" placeholder="4) ..." class="mt2" />
          <el-input v-model="pdfForm.form_data.item5" placeholder="5) ..." class="mt2" />
        </el-form-item>
        <el-form-item v-if="pdfForm.document_type === 'statement'" label="Текст заявления">
          <el-input v-model="pdfForm.form_data.body_text" type="textarea" :rows="8" />
        </el-form-item>
        <el-form-item v-if="showOfficialFields" label="Приложения (если есть)">
          <el-input v-model="pdfForm.form_data.attachments" type="textarea" :rows="3" placeholder="Например: копия паспорта на 1 л., фото на 2 л." />
        </el-form-item>
        <el-form-item v-if="showOfficialFields" label="Подпись (ФИО/должность справа снизу)">
          <el-input v-model="pdfForm.form_data.sign_name" placeholder="Например: О.Р. Седых" />
        </el-form-item>
        <el-form-item label="Формат файла">
          <el-radio-group v-model="pdfForm.output_format">
            <el-radio-button value="pdf">PDF</el-radio-button>
            <el-radio-button value="rtf">RTF</el-radio-button>
            <el-radio-button value="docx">DOCX</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <el-progress v-if="pdfPolling" :indeterminate="true" />
      <el-alert
        v-if="pdfReadyDownload"
        type="success"
        :closable="false"
        show-icon
        class="pdf-ready"
        title="Документ готов"
        description="Нажмите «Скачать», чтобы сохранить файл на устройство."
      />
      <template #footer>
        <el-button @click="closePdfModal">Закрыть</el-button>
        <el-button
          v-if="pdfReadyDownload"
          type="success"
          @click="downloadReadyPdf"
        >
          Скачать
        </el-button>
        <el-button v-else type="primary" :loading="pdfPolling" @click="runPdf">Сгенерировать</el-button>
      </template>
    </Modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import FileUploader from '@/components/FileUploader.vue'
import { useRoute } from 'vue-router'
import http from '@/api/http'
import { downloadAuthenticated, downloadErrorMessage } from '@/api/download'
import { useAuthStore } from '@/stores/auth'
import {
  CASE_STATUS,
  CASE_CATEGORY_OPTIONS,
  DOCUMENT_TYPE_OPTIONS,
  apiErrorLabel,
} from '@/i18n/ru'
import Timeline from '@/components/Timeline.vue'
import Modal from '@/components/Modal.vue'
import { ElMessage } from 'element-plus'

const route = useRoute()
const auth = useAuthStore()
const loading = ref(true)
const cs = ref(null)
const editing = ref(false)
const edit = reactive({ title: '', amount: 0, category: '', defendant: '', lawyer_id: null })
const statusDraft = ref('')
const prevStatus = ref('')
const statusDlg = ref(false)
const statusComment = ref('')
const events = ref([])
const evPage = ref(1)
const evLimit = ref(20)
const evTotal = ref(0)
const evDlg = ref(false)
const evForm = reactive({
  type: 'lawyer_comment',
  comment: '',
  event_date: '',
  court_name: '',
  hearing_date: '',
  hearing_format: '',
  decision_result: '',
  from_whom: '',
  instance: '',
  writ_number: '',
  payment_amount: 0,
  payment_purpose: '',
  source_document_task_id: '',
  file_ids: [],
})
const eventTypesMeta = ref([])
const evTypes = computed(() =>
  eventTypesMeta.value.length
    ? eventTypesMeta.value.map((t) => ({ v: t.code, l: t.name }))
    : [
        { v: 'lawyer_comment', l: 'Комментарий' },
        { v: 'claim_filed', l: 'Иск подан' },
        { v: 'response_received', l: 'Ответ получен' },
        { v: 'hearing_scheduled', l: 'Заседание' },
        { v: 'decision_made', l: 'Решение' },
        { v: 'appeal_filed', l: 'Апелляция' },
        { v: 'writ_received', l: 'Исполнительный лист' },
        { v: 'payment', l: 'Оплата' },
        { v: 'incoming_document', l: 'Входящий документ' },
        { v: 'outgoing_document', l: 'Исходящий документ' },
      ]
)
const eventNeedsAttachment = computed(() => {
  const t = eventTypesMeta.value.find((x) => x.code === evForm.type)
  return t?.requires_attachment === true
})
const evPendingFiles = ref([])
const workflowStages = ref([])
const caseDocuments = ref([])
const lastGeneratedDoc = ref(null)

/** Тип события → типы сгенерированных документов для привязки */
const EVENT_DOC_TYPES = {
  claim_filed: ['claim'],
  response_received: ['prejudice', 'motion', 'statement'],
  incoming_document: [],
  outgoing_document: ['claim', 'contract', 'prejudice', 'motion', 'report', 'info_request', 'statement'],
  decision_made: [],
  appeal_filed: ['motion', 'statement'],
  writ_received: [],
}

const filteredCaseDocuments = computed(() => {
  const allowed = EVENT_DOC_TYPES[evForm.type]
  const docs = caseDocuments.value || []
  if (allowed === undefined) return docs
  if (Array.isArray(allowed) && allowed.length === 0) return docs
  return docs.filter((d) => allowed.includes(d.document_type))
})

const caseFiles = ref([])
const lawyers = ref([])
const pdfOpen = ref(false)
const pdfPolling = ref(false)
const pdfReadyDownload = ref(null)
const pdfForm = reactive({
  document_type: 'claim',
  output_format: 'pdf',
  form_data: {
    // official blocks
    to_block: '',
    from_block: '',
    attachments: '',
    sign_name: '',
    // existing
    claim_text: '',
    subject: '',
    court_name: '',
    // report / request / statement
    request_date: '',
    item1: '',
    item2: '',
    item3: '',
    item4: '',
    item5: '',
    body_text: '',
  },
})
let pollTimer

/** Должен совпадать с caseTransitions в backend/internal/http/cases.go */
const CASE_TRANSITIONS = {
  new: ['in_progress'],
  in_progress: ['court', 'closed'],
  court: ['enforcement', 'closed'],
  enforcement: ['closed'],
  closed: ['archived'],
  archived: [],
}

const categoryOptions = CASE_CATEGORY_OPTIONS
const documentTypeOptions = DOCUMENT_TYPE_OPTIONS

const canWrite = computed(() => {
  if (cs.value?.can_write != null) return Boolean(cs.value.can_write)
  if (auth.isObserver) return false
  return auth.isAdmin || auth.isLawyer
})

function docLabel(d) {
  const fmt = (d.output_format || 'pdf').toUpperCase()
  return `${d.document_type || 'документ'} (${fmt})`
}

function onEventFileUpload(file) {
  evPendingFiles.value = file ? [file] : []
  evForm.source_document_task_id = ''
}

function suggestDocForEvent() {
  if (!eventNeedsAttachment.value) return
  if (evForm.source_document_task_id || evPendingFiles.value.length) return
  const last = lastGeneratedDoc.value
  if (last?.task_id) {
    const ok =
      !EVENT_DOC_TYPES[evForm.type]?.length ||
      EVENT_DOC_TYPES[evForm.type].includes(last.document_type)
    if (ok) {
      evForm.source_document_task_id = last.task_id
      return
    }
  }
  const first = filteredCaseDocuments.value[0]
  if (first?.task_id) evForm.source_document_task_id = first.task_id
}

watch(() => evForm.type, () => {
  if (evDlg.value) suggestDocForEvent()
})

const statusOptions = computed(() => {
  const st = cs.value?.status
  if (!st) return []
  const next = CASE_TRANSITIONS[st] ?? []
  const values = [st, ...next]
  const seen = new Set()
  const uniq = values.filter((v) => {
    if (seen.has(v)) return false
    seen.add(v)
    return true
  })
  return uniq.map((v) => ({ value: v, label: CASE_STATUS[v] || v }))
})

const canChangeStatus = computed(() => {
  const st = cs.value?.status
  if (!st) return false
  return (CASE_TRANSITIONS[st] ?? []).length > 0
})

const showPdfExtra = computed(() => ['contract', 'prejudice', 'motion'].includes(pdfForm.document_type))
const showOfficialFields = computed(() => ['claim', 'contract', 'prejudice', 'motion', 'report', 'info_request', 'statement'].includes(pdfForm.document_type))

function apiErrMessage(err, fallback) {
  const d = err?.response?.data
  if (typeof d?.message === 'string' && d.message.trim()) return d.message.trim()
  if (typeof d?.error === 'string' && d.error.trim()) {
    return apiErrorLabel(d.error, d.error.trim())
  }
  return fallback
}

function cancelStatus() {
  statusDraft.value = prevStatus.value
  statusDlg.value = false
}

function clientLabel(cl) {
  if (!cl) return ''
  if (cl.client_type === 'legal' && cl.full_name_legal) return cl.full_name_legal
  return [cl.last_name, cl.first_name, cl.middle_name].filter(Boolean).join(' ')
}

function buildDefaultFromBlock() {
  const c = cs.value
  if (!c) return ''
  const lines = []
  const clients = c.clients || []
  const plaintiff = clients.map(clientLabel).filter(Boolean).join(', ')
  if (plaintiff) {
    lines.push(`Истец: ${plaintiff}`)
    lines.push('адрес: _________________________________________')
    lines.push('тел.: _________________________________________')
  }
  if (c.defendant) {
    if (lines.length) lines.push('')
    lines.push(`Ответчик: ${c.defendant}`)
    lines.push('адрес: _________________________________________')
  }
  if (c.amount) {
    if (lines.length) lines.push('')
    lines.push(`Цена иска: ${c.amount} руб.`)
  }
  return lines.join('\n')
}

function syncCourtToBlock() {
  const court = (pdfForm.form_data.court_name || '').trim()
  if (!court) return
  pdfForm.form_data.to_block = court.toLowerCase().startsWith('в ') ? court : `В ${court}`
}

function openPdfDialog() {
  if (!pdfForm.form_data.from_block) {
    pdfForm.form_data.from_block = buildDefaultFromBlock()
  }
  if (!pdfForm.form_data.sign_name && cs.value?.lawyer_name) {
    pdfForm.form_data.sign_name = cs.value.lawyer_name
  }
  if (!pdfForm.form_data.claim_text && cs.value?.title) {
    pdfForm.form_data.claim_text = `Спор связан с: ${cs.value.title}.`
  }
  pdfOpen.value = true
}

function hydrateEdit() {
  if (!cs.value) return
  edit.title = cs.value.title
  edit.amount = cs.value.amount
  edit.category = cs.value.category || ''
  edit.defendant = cs.value.defendant || ''
  edit.lawyer_id = cs.value.lawyer_id
  statusDraft.value = cs.value.status
  prevStatus.value = cs.value.status
}

async function loadCase() {
  const { data } = await http.get(`/api/cases/${route.params.id}`)
  cs.value = data
  hydrateEdit()
}

async function loadEvents() {
  const { data } = await http.get(`/api/cases/${route.params.id}/events`, {
    params: { limit: evLimit.value, offset: (evPage.value - 1) * evLimit.value },
  })
  events.value = data.events || []
  evTotal.value = data.total || 0
}

async function loadFiles() {
  const { data } = await http.get(`/api/cases/${route.params.id}/files`)
  caseFiles.value = data.files || []
}

async function loadWorkflow() {
  try {
    const { data } = await http.get(`/api/cases/${route.params.id}/workflow`)
    workflowStages.value = data.stages || []
  } catch {
    workflowStages.value = []
  }
}

async function loadCaseDocuments() {
  try {
    const { data } = await http.get(`/api/cases/${route.params.id}/documents`)
    caseDocuments.value = data.documents || []
  } catch {
    caseDocuments.value = []
  }
}

async function loadEventTypes() {
  try {
    const { data } = await http.get('/api/event-types')
    eventTypesMeta.value = data.event_types || []
  } catch {
    eventTypesMeta.value = []
  }
}

async function loadLawyers() {
  if (!auth.isAdmin) return
  const { data } = await http.get('/api/users', { params: { role: 'lawyer', active_only: '1' } })
  lawyers.value = data.users || []
}

async function loadAll() {
  loading.value = true
  cs.value = null
  try {
    await loadLawyers()
    await loadEventTypes()
    await loadCase()
    await loadWorkflow()
    await loadCaseDocuments()
    await loadEvents()
    await loadFiles()
  } catch (e) {
    cs.value = null
    ElMessage.error(apiErrMessage(e, 'Не удалось открыть дело'))
  } finally {
    loading.value = false
  }
}

function openStatusDlg() {
  if (statusDraft.value === prevStatus.value) return
  statusDlg.value = true
  statusComment.value = ''
}

async function applyStatus() {
  if (!statusComment.value.trim()) {
    ElMessage.warning('Нужен комментарий')
    return
  }
  try {
    await http.put(`/api/cases/${Number(route.params.id)}`, {
      status: statusDraft.value,
      status_change_comment: statusComment.value,
      title: edit.title,
      amount: edit.amount ?? 0,
      category: edit.category || '',
      defendant: edit.defendant,
      lawyer_id:
        auth.isAdmin && edit.lawyer_id != null && Number(edit.lawyer_id) > 0
          ? Number(edit.lawyer_id)
          : undefined,
    })
    ElMessage.success('Статус обновлён')
    statusDlg.value = false
    await loadAll()
  } catch (e) {
    statusDraft.value = prevStatus.value
    statusDlg.value = false
    ElMessage.error(apiErrMessage(e, 'Не удалось сменить статус'))
  }
}

async function saveCase() {
  try {
    await http.put(`/api/cases/${Number(route.params.id)}`, {
      title: edit.title,
      client_ids: (cs.value.clients || []).map((c) => Number(c.id)),
      amount: edit.amount ?? 0,
      category: edit.category || '',
      defendant: edit.defendant,
      lawyer_id:
        auth.isAdmin && edit.lawyer_id != null && Number(edit.lawyer_id) > 0
          ? Number(edit.lawyer_id)
          : undefined,
    })
    ElMessage.success('Сохранено')
    editing.value = false
    await loadAll()
  } catch (e) {
    ElMessage.error(apiErrMessage(e, 'Не удалось сохранить'))
  }
}

function openEvDlg() {
  evDlg.value = true
  evPendingFiles.value = []
  Object.assign(evForm, {
    type: 'lawyer_comment',
    comment: '',
    event_date: new Date().toISOString().slice(0, 10),
    court_name: '',
    hearing_date: '',
    hearing_format: 'offline',
    decision_result: '',
    from_whom: '',
    instance: '',
    writ_number: '',
    payment_amount: 0,
    payment_purpose: '',
    source_document_task_id: '',
    file_ids: [],
  })
  loadCaseDocuments().then(() => suggestDocForEvent())
}

function openEvDlgForClaim() {
  openEvDlg()
  evForm.type = 'claim_filed'
  evForm.comment = evForm.comment || 'Иск подан'
  suggestDocForEvent()
}

async function saveEvent() {
  if (!evForm.comment?.trim()) {
    ElMessage.warning('Укажите комментарий')
    return
  }
  if (eventNeedsAttachment.value && !evForm.source_document_task_id && !evPendingFiles.value.length) {
    ElMessage.warning('Прикрепите документ (файл или сгенерированный по делу)')
    return
  }
  const fileIds = []
  for (const f of evPendingFiles.value) {
    const fd = new FormData()
    fd.append('file', f)
    fd.append('case_id', route.params.id)
    const up = await http.post('/api/files/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
    if (up.data?.id) fileIds.push(Number(up.data.id))
  }
  const body = { ...evForm, file_ids: fileIds }
  body.payment_amount = body.payment_amount || undefined
  if (!body.source_document_task_id) delete body.source_document_task_id
  try {
    await http.post(`/api/cases/${route.params.id}/events`, body)
    ElMessage.success('Событие добавлено')
    evDlg.value = false
    lastGeneratedDoc.value = null
    await loadEvents()
    loadWorkflow()
    loadCaseDocuments()
  } catch (e) {
    ElMessage.error(apiErrMessage(e, 'Не удалось добавить событие'))
  }
}

function docFilename(d, fallback = 'document') {
  const ext = (d.output_format || 'pdf').toLowerCase()
  const base = DOCUMENT_TYPE_OPTIONS.find((o) => o.value === d.document_type)?.label || fallback
  return `${base}.${ext}`
}

function downloadGeneratedDoc(row) {
  downloadFile(row.download_url, docFilename(row))
}

function closePdfModal() {
  pdfOpen.value = false
  pdfReadyDownload.value = null
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  pdfPolling.value = false
}

async function downloadReadyPdf() {
  const d = pdfReadyDownload.value
  if (!d?.url) return
  try {
    await downloadAuthenticated(d.url, d.name)
    ElMessage.success('Файл сохранён')
    closePdfModal()
  } catch (e) {
    ElMessage.error(downloadErrorMessage(e))
  }
}

async function downloadFile(url, name) {
  try {
    await downloadAuthenticated(url, name || 'file')
  } catch (e) {
    ElMessage.error(downloadErrorMessage(e))
  }
}

async function uploadCaseFile(file) {
  const fd = new FormData()
  fd.append('file', file)
  fd.append('case_id', route.params.id)
  await http.post('/api/files/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
  ElMessage.success('Файл загружен')
  loadFiles()
}

async function runPdf() {
  pdfPolling.value = true
  pdfReadyDownload.value = null
  try {
    const { data } = await http.post('/api/documents/generate', {
      document_type: pdfForm.document_type,
      case_id: Number(route.params.id),
      form_data: pdfForm.form_data,
      output_format: pdfForm.output_format || 'pdf',
    })
    const taskId = data.task_id
    const ext = pdfForm.output_format === 'docx' ? 'docx' : pdfForm.output_format === 'rtf' ? 'rtf' : 'pdf'
    const docName = docFilename({ document_type: pdfForm.document_type, output_format: ext })
    pollTimer = setInterval(async () => {
      try {
        const st = await http.get(`/api/documents/status/${taskId}`)
        if (st.data.status === 'completed') {
          clearInterval(pollTimer)
          pollTimer = null
          pdfPolling.value = false
          const url = st.data.file_url
          if (!url) {
            ElMessage.error('Документ готов, но ссылка на скачивание отсутствует')
            return
          }
          lastGeneratedDoc.value = { task_id: taskId, document_type: pdfForm.document_type }
          pdfReadyDownload.value = { url, name: docName, task_id: taskId }
          loadCaseDocuments()
          ElMessage.success('Документ готов — нажмите «Скачать»')
          if (pdfForm.document_type === 'claim') {
            ElMessage.info('Добавьте событие «Иск подан» — документ можно привязать к хронологии.')
          }
        } else if (st.data.status === 'failed') {
          clearInterval(pollTimer)
          pollTimer = null
          pdfPolling.value = false
          ElMessage.error(st.data.error_message || 'Ошибка формирования документа')
        }
      } catch {
        clearInterval(pollTimer)
        pollTimer = null
        pdfPolling.value = false
        ElMessage.error('Не удалось проверить статус документа')
      }
    }, 2000)
  } catch {
    pdfPolling.value = false
    ElMessage.error('Очередь недоступна или ошибка')
  }
}

watch(
  () => route.params.id,
  () => loadAll()
)

onMounted(loadAll)
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.card {
  margin-top: 16px;
}
.head-row {
  display: flex;
  gap: 16px;
  align-items: flex-end;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.grow {
  flex: 1;
  min-width: 200px;
}
.muted {
  color: var(--app-text-muted);
  font-size: 12px;
}
.former {
  color: var(--app-warning-text);
  font-size: 13px;
  margin: 8px 0;
}
.lawyer-edit {
  margin-top: 8px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.mt {
  margin-top: 12px;
}
.mb {
  margin-bottom: 12px;
}
.ev-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.ev-attach-hint {
  margin-bottom: 12px;
}
.mt2 {
  margin-top: 8px;
}
.pager {
  margin-top: 8px;
  justify-content: flex-end;
}
.workflow-track {
  display: flex;
  flex-direction: column;
  gap: 0;
  max-width: 720px;
}
.workflow-row {
  display: flex;
  gap: 14px;
  min-height: 52px;
}
.workflow-marker {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
  width: 28px;
}
.workflow-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  font-size: 12px;
  font-weight: 700;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
  border: 2px solid var(--el-border-color);
}
.workflow-row--done .workflow-dot {
  color: var(--el-color-success);
  border-color: var(--el-color-success-light-5);
  background: var(--el-color-success-light-9);
}
.workflow-line {
  flex: 1;
  width: 2px;
  min-height: 12px;
  margin: 4px 0;
  background: var(--el-border-color-lighter);
}
.workflow-row--done .workflow-line {
  background: var(--el-color-success-light-7);
}
.workflow-body {
  flex: 1;
  padding-bottom: 16px;
  min-width: 0;
}
.workflow-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.workflow-title {
  font-size: 14px;
  font-weight: 600;
}
.workflow-comment {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.45;
  color: var(--el-text-color-secondary);
  word-break: break-word;
}
.small {
  font-size: 12px;
}
</style>
