<template>
  <div>
    <el-table v-loading="loading" :data="rows" stripe style="width: 100%" @sort-change="onSort">
      <slot />
    </el-table>
    <div v-if="total > pageSize" class="pager">
      <el-pagination
        background
        layout="prev, pager, next, ->, total"
        :total="total"
        :page-size="pageSize"
        :current-page="page"
        @current-change="emit('page-change', $event)"
      />
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  loading: Boolean,
  rows: { type: Array, default: () => [] },
  total: { type: Number, default: 0 },
  page: { type: Number, default: 1 },
  pageSize: { type: Number, default: 20 },
})
const emit = defineEmits(['page-change', 'sort-change'])

function onSort(evt) {
  emit('sort-change', evt)
}
</script>

<style scoped>
.pager {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
