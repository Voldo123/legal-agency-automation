<template>
  <el-timeline v-if="events.length">
    <el-timeline-item
      v-for="ev in events"
      :key="ev.id"
      :timestamp="formatTs(ev)"
      placement="top"
      :type="timelineType(ev.type)"
    >
      <el-card shadow="hover">
        <div class="ev-type">{{ typeLabel(ev.type) }}</div>
        <p class="comment">{{ ev.comment }}</p>
        <div v-if="ev.files?.length" class="files">
          <span class="files-label">Прикреплённые документы:</span>
          <el-link
            v-for="f in ev.files"
            :key="f.id"
            type="primary"
            @click="downloadFile(f.download_url, f.file_name)"
          >
            {{ f.file_name }}
          </el-link>
        </div>
      </el-card>
    </el-timeline-item>
  </el-timeline>
  <el-empty v-else description="Нет событий" />
</template>

<script setup>
import { downloadAuthenticated } from '@/api/download'
import { ElMessage } from 'element-plus'

defineProps({
  events: { type: Array, default: () => [] },
})

async function downloadFile(url, name) {
  try {
    await downloadAuthenticated(url, name || 'file')
  } catch {
    ElMessage.error('Не удалось скачать файл')
  }
}

const TYPE_LABELS = {
  claim_filed: 'Иск подан',
  response_received: 'Ответ получен',
  hearing_scheduled: 'Заседание',
  decision_made: 'Решение',
  appeal_filed: 'Апелляция',
  writ_received: 'Исполнительный лист',
  payment: 'Оплата',
  lawyer_comment: 'Комментарий',
  incoming_document: 'Входящий документ',
  outgoing_document: 'Исходящий документ',
}

function typeLabel(t) {
  return TYPE_LABELS[t] || t
}

function timelineType(t) {
  if (t === 'hearing_scheduled') return 'warning'
  if (t === 'payment') return 'success'
  return 'primary'
}

function formatTs(ev) {
  return `${ev.event_date || ''} ${ev.hearing_date ? new Date(ev.hearing_date).toLocaleString('ru-RU') : ''}`.trim()
}
</script>

<style scoped>
.ev-type {
  font-weight: 600;
  margin-bottom: 8px;
}
.comment {
  margin: 0;
  white-space: pre-wrap;
  color: #606266;
}
.files {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.files-label {
  font-size: 12px;
  color: var(--app-text-muted, #909399);
  margin-right: 4px;
}
</style>
