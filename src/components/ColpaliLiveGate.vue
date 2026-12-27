<template>
  <div class="gate">
    <table class="gate-table">
      <thead>
        <tr>
          <th scope="col">When</th>
          <th v-for="l in lists" :key="l" scope="col">
            <span class="swatch" :style="{ background: RUN_COLORS[l] }" />{{ l }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.id">
          <th scope="row" class="gate-when">{{ row.when }}</th>
          <td v-for="l in lists" :key="l" :class="cellClass(row[l])">
            {{ row[l] }}
          </td>
        </tr>
      </tbody>
    </table>
    <div class="legend">
      <span class="legend-item"><span class="dot dot--hit" />labeled moment ({{ target }})</span>
      <span class="legend-item"><span class="dot dot--other" />another page ranked first</span>
      <span class="legend-item"><span class="dot dot--none" />empty list</span>
    </div>
  </div>
</template>

<script setup>
import { RUN_COLORS } from 'src/data/colpaliResults'

const props = defineProps({
  rows: { type: Array, required: true },
  lists: { type: Array, required: true },
  target: { type: String, required: true }
})

function cellClass(v) {
  if (v === props.target) return 'cell cell--hit'
  if (v === 'none') return 'cell cell--none'
  return 'cell cell--other'
}
</script>

<style scoped>
.gate {
  overflow-x: auto;
}
.gate-table {
  width: 100%;
  min-width: 620px;
  border-collapse: separate;
  border-spacing: 4px;
  font-size: 0.85rem;
}
.gate-table thead th {
  text-align: left;
  font-weight: 700;
  color: #12202c;
  text-transform: capitalize;
  padding: 0.25rem 0.4rem;
}
.swatch {
  display: inline-block;
  width: 9px;
  height: 9px;
  border-radius: 2px;
  margin-right: 0.35rem;
}
.gate-when {
  text-align: left;
  font-weight: 600;
  color: #3d5263;
  padding: 0.45rem 0.5rem;
  max-width: 220px;
}
.cell {
  border-radius: 8px;
  padding: 0.45rem 0.55rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.78rem;
}
.cell--hit {
  background: #1f6f62;
  color: #fff;
  font-weight: 700;
}
.cell--other {
  background: #eef2f5;
  color: #3d5263;
}
.cell--none {
  background: transparent;
  color: #8a9aa8;
  border: 1px dashed #c3ced6;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 0.9rem;
  margin-top: 0.35rem;
  font-size: 0.78rem;
  color: #5a7386;
}
.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}
.dot {
  width: 10px;
  height: 10px;
  border-radius: 3px;
}
.dot--hit {
  background: #1f6f62;
}
.dot--other {
  background: #eef2f5;
  border: 1px solid #c3ced6;
}
.dot--none {
  border: 1px dashed #c3ced6;
}
</style>
