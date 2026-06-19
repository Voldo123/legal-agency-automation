<template>
  <el-upload
    drag
    :auto-upload="false"
    :show-file-list="false"
    :on-change="onFile"
    :disabled="disabled"
  >
    <el-icon class="el-icon--upload"><upload-filled /></el-icon>
    <div class="el-upload__text">Перетащите файл или <em>нажмите</em></div>
    <template #tip>
      <div class="tip">До 20 МБ</div>
    </template>
  </el-upload>
</template>

<script setup>
import { UploadFilled } from '@element-plus/icons-vue'

const props = defineProps({
  disabled: Boolean,
})

const emit = defineEmits(['file'])

function onFile(uploadFile) {
  if (props.disabled) return
  const raw = uploadFile.raw
  if (raw) emit('file', raw)
}
</script>

<style scoped>
.tip {
  font-size: 12px;
  color: var(--app-text-muted);
  margin-top: 8px;
}
</style>
