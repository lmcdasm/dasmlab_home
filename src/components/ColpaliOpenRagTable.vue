<template>
  <div class="table-wrap">
    <table class="metrics">
      <thead>
        <tr>
          <th>Source</th>
          <th>Questions</th>
          <th>Visual</th>
          <th>Text</th>
          <th>Dense</th>
          <th>Fused</th>
          <th>Docs2DB</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in sources" :key="row.source">
          <td>{{ row.source }}</td>
          <td>{{ row.questions }}</td>
          <td>{{ cell(row.visual) }}</td>
          <td>{{ cell(row.text) }}</td>
          <td>{{ cell(row.dense) }}</td>
          <td>{{ cell(row.fused) }}</td>
          <td>{{ cell(row.docs2db) }}</td>
        </tr>
      </tbody>
    </table>
    <p class="hint">Each cell is Recall@5 / MRR / nDCG@5.</p>
  </div>
</template>

<script setup>
defineProps({
  sources: { type: Array, required: true }
})

function fmt(n) {
  return Number(n).toFixed(3)
}

function cell(triple) {
  return `${fmt(triple.recall)} / ${fmt(triple.mrr)} / ${fmt(triple.ndcg)}`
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
  font-size: 0.8rem;
  min-width: 720px;
}
.metrics th,
.metrics td {
  text-align: left;
  padding: 0.4rem 0.45rem;
  border-bottom: 1px solid rgba(28, 52, 73, 0.1);
  color: #3d5263;
  white-space: nowrap;
}
.metrics th {
  font-size: 0.68rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #1f6f62;
}
.hint {
  margin: 0.45rem 0 0;
  font-size: 0.75rem;
  color: #5a7386;
}
</style>
