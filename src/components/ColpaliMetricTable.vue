<template>
  <div class="table-wrap">
    <table class="metrics">
      <thead>
        <tr>
          <th>Run</th>
          <th v-if="showDevice">Device</th>
          <th>Recall@5</th>
          <th>MRR</th>
          <th>nDCG@5</th>
          <th v-if="showLatency">p50 / p95</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.id">
          <td>
            <span class="swatch" :style="{ background: RUN_COLORS[row.id] }" />
            {{ row.name }}
          </td>
          <td v-if="showDevice">{{ row.device }}</td>
          <td>{{ fmt(row.recall) }}</td>
          <td>{{ fmt(row.mrr) }}</td>
          <td>{{ fmt(row.ndcg) }}</td>
          <td v-if="showLatency">{{ latency(row) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { RUN_COLORS } from 'src/data/colpaliResults'

defineProps({
  rows: { type: Array, required: true },
  showDevice: { type: Boolean, default: false },
  showLatency: { type: Boolean, default: false }
})

function fmt(n) {
  return Number(n).toFixed(3)
}

function latency(row) {
  if (row.p50 == null) return '—'
  return `${row.p50} ms / ${row.p95} ms`
}
</script>

<style scoped>
.table-wrap {
  overflow-x: auto;
  margin-top: 0.75rem;
}
.metrics {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.86rem;
}
.metrics th,
.metrics td {
  text-align: left;
  padding: 0.4rem 0.45rem;
  border-bottom: 1px solid rgba(28, 52, 73, 0.1);
  color: #3d5263;
}
.metrics th {
  font-size: 0.7rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #1f6f62;
}
.swatch {
  display: inline-block;
  width: 0.55rem;
  height: 0.55rem;
  border-radius: 99px;
  margin-right: 0.35rem;
}
</style>
