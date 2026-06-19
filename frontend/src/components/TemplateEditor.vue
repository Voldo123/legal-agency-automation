<template>
  <div>
    <div class="hint">
      Переменные: <code>&#123;&#123; agency.name &#125;&#125;</code>, <code>&#123;&#123; case.number &#125;&#125;</code> и т.д.
    </div>
    <el-input
      v-model="local"
      type="textarea"
      :rows="rows"
      class="mono"
      placeholder="Шаблон в формате HTML"
    />
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  rows: { type: Number, default: 18 },
})

const emit = defineEmits(['update:modelValue'])

const local = ref(props.modelValue)
watch(
  () => props.modelValue,
  (v) => {
    local.value = v
  }
)
watch(local, (v) => emit('update:modelValue', v))
</script>

<style scoped>
.mono :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
}
.hint {
  font-size: 12px;
  color: var(--app-text-muted);
  margin-bottom: 8px;
}
code {
  background: #f4f4f5;
  padding: 2px 6px;
  border-radius: 4px;
}
</style>
