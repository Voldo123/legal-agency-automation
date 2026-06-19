<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Шаблоны документов</h1>
      <p class="page-lead">HTML-шаблоны для автоматического формирования PDF.</p>
    </div>
    <div class="toolbar">
      <el-select v-model="filterType" placeholder="Все типы" clearable style="width: 220px" @change="load">
        <el-option v-for="t in templateTypeOptions" :key="t.value" :label="t.label" :value="t.value" />
      </el-select>
      <el-button type="primary" @click="openCreate">+ Создать</el-button>
      <el-button @click="load">Обновить</el-button>
      <span v-if="rows.length" class="count">Всего: {{ rows.length }}</span>
    </div>
    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="name" label="Название" />
      <el-table-column label="Тип" width="240">
        <template #default="{ row }">{{ templateTypeLabel(row.type) }}</template>
      </el-table-column>
      <el-table-column prop="updated_at" label="Изменён" width="200" />
      <el-table-column width="180">
        <template #default="{ row }">
          <el-button link type="primary" @click="editRow(row)">Редактировать</el-button>
          <el-button link type="danger" @click="delRow(row)">Удалить</el-button>
        </template>
      </el-table-column>
    </el-table>

    <Modal v-model="dlg" :title="dlgTitle" width="720px">
      <el-form v-if="mode === 'create'" label-width="120px">
        <el-form-item label="Название"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="Тип">
          <el-select v-model="form.type" style="width: 100%">
            <el-option v-for="t in templateTypeOptions" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>
      </el-form>
      <TemplateEditor v-model="form.content" />
      <template #footer>
        <el-button @click="dlg = false">Закрыть</el-button>
        <el-button type="primary" @click="save">Сохранить</el-button>
      </template>
    </Modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import http from '@/api/http'
import Modal from '@/components/Modal.vue'
import TemplateEditor from '@/components/TemplateEditor.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { templateTypeLabel, TEMPLATE_TYPE_OPTIONS } from '@/i18n/ru'

const templateTypeOptions = TEMPLATE_TYPE_OPTIONS
const loading = ref(false)
const rows = ref([])
const filterType = ref('')
const dlg = ref(false)
const mode = ref('create')
const form = reactive({ id: null, name: '', type: 'claim', content: '' })

const dlgTitle = computed(() => (mode.value === 'create' ? 'Новый шаблон' : 'Редактирование'))

async function load() {
  const params = filterType.value ? { type: filterType.value } : undefined
  const { data } = await http.get('/api/templates', { params })
  rows.value = data.templates
}

function openCreate() {
  mode.value = 'create'
  Object.assign(form, { id: null, name: '', type: 'claim', content: '<p>{{ agency.name }}</p>' })
  dlg.value = true
}

async function editRow(row) {
  mode.value = 'edit'
  const { data } = await http.get(`/api/templates/${row.id}`)
  Object.assign(form, { id: data.id, name: data.name, type: data.type, content: data.content })
  dlg.value = true
}

async function save() {
  if (mode.value === 'create') {
    await http.post('/api/templates', { name: form.name, type: form.type, content: form.content })
    ElMessage.success('Создано')
  } else {
    await http.put(`/api/templates/${form.id}`, { name: form.name, content: form.content })
    ElMessage.success('Сохранено')
  }
  dlg.value = false
  load()
}

async function delRow(row) {
  await ElMessageBox.confirm('Мягкое удаление шаблона?', 'Удалить', { type: 'warning' })
  await http.delete(`/api/templates/${row.id}`)
  ElMessage.success('Удалено')
  load()
}

onMounted(load)
</script>

<style scoped>
.page-head {
  margin-bottom: 16px;
}
.page-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
}
.page-lead {
  margin: 0;
  font-size: 14px;
  color: var(--app-text-muted, #5c6b7a);
}
.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}
.count {
  font-size: 13px;
  color: var(--app-text-muted, #5c6b7a);
  margin-left: auto;
}
</style>
