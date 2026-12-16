<template>
  <div class="chart" ref="wrap">
    <svg ref="svgEl" class="chart-svg" role="img" :aria-label="ariaLabel" />
    <div v-if="tip.show" class="chart-tip" :style="{ left: tip.x + 'px', top: tip.y + 'px' }">
      <strong>{{ tip.run }}</strong>
      <span>{{ tip.metric }} {{ tip.value }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as d3 from 'd3'
import { METRIC_KEYS, RUN_COLORS } from 'src/data/colpaliResults'

const props = defineProps({
  rows: { type: Array, required: true },
  title: { type: String, default: 'Retrieval metrics' }
})

const wrap = ref(null)
const svgEl = ref(null)
const tip = ref({ show: false, x: 0, y: 0, run: '', metric: '', value: '' })
let ro = null

const ariaLabel = computed(() => {
  const bits = props.rows.map((r) => `${r.name} Recall@5 ${fmt(r.recall)}`)
  return `${props.title}. ${bits.join('. ')}`
})

function fmt(n) {
  return Number(n).toFixed(3)
}

function draw() {
  const el = svgEl.value
  const box = wrap.value
  if (!el || !box) return

  const width = Math.max(320, box.clientWidth)
  const height = width < 560 ? 320 : 280
  const margin = { top: 18, right: 16, bottom: width < 560 ? 78 : 52, left: 44 }
  const innerW = width - margin.left - margin.right
  const innerH = height - margin.top - margin.bottom

  const svg = d3.select(el)
  svg.selectAll('*').remove()
  svg.attr('viewBox', `0 0 ${width} ${height}`).attr('width', width).attr('height', height)

  const g = svg.append('g').attr('transform', `translate(${margin.left},${margin.top})`)

  const runs = props.rows.map((r) => r.name)
  const metrics = METRIC_KEYS
  const x0 = d3.scaleBand().domain(runs).range([0, innerW]).padding(0.22)
  const x1 = d3.scaleBand().domain(metrics.map((m) => m.key)).range([0, x0.bandwidth()]).padding(0.12)
  const y = d3.scaleLinear().domain([0, 1]).nice().range([innerH, 0])

  g.append('g')
    .attr('class', 'grid')
    .call(d3.axisLeft(y).ticks(5).tickSize(-innerW).tickFormat(''))
    .selectAll('line')
    .attr('stroke', 'rgba(31, 111, 98, 0.12)')
  g.select('.grid .domain').remove()

  g.append('g')
    .attr('transform', `translate(0,${innerH})`)
    .call(d3.axisBottom(x0).tickSize(0))
    .selectAll('text')
    .attr('fill', '#3d5263')
    .attr('font-size', width < 560 ? 10 : 11)
    .attr('font-family', 'Outfit, sans-serif')
    .attr('transform', width < 560 ? 'rotate(-28)' : null)
    .style('text-anchor', width < 560 ? 'end' : 'middle')
    .attr('dx', width < 560 ? '-0.4em' : null)
    .attr('dy', width < 560 ? '0.15em' : '0.9em')

  g.append('g')
    .call(d3.axisLeft(y).ticks(5).tickFormat(d3.format('.1f')))
    .selectAll('text')
    .attr('fill', '#5a7386')
    .attr('font-size', 11)
    .attr('font-family', 'Outfit, sans-serif')
  g.selectAll('.domain').attr('stroke', 'rgba(28, 52, 73, 0.2)')

  const groups = g
    .selectAll('.run')
    .data(props.rows)
    .join('g')
    .attr('class', 'run')
    .attr('transform', (d) => `translate(${x0(d.name)},0)`)

  groups
    .selectAll('rect')
    .data((d) => metrics.map((m) => ({ run: d, metric: m, value: d[m.key] })))
    .join('rect')
    .attr('x', (d) => x1(d.metric.key))
    .attr('width', x1.bandwidth())
    .attr('rx', 4)
    .attr('fill', (d) => RUN_COLORS[d.run.id] || '#1f6f62')
    .attr('opacity', (d) => (d.metric.key === 'recall' ? 1 : d.metric.key === 'mrr' ? 0.78 : 0.58))
    .attr('y', innerH)
    .attr('height', 0)
    .on('pointerenter', function (event, d) {
      d3.select(this).attr('opacity', 1)
      const rect = wrap.value.getBoundingClientRect()
      tip.value = {
        show: true,
        x: event.clientX - rect.left + 12,
        y: event.clientY - rect.top - 8,
        run: d.run.name,
        metric: d.metric.label,
        value: fmt(d.value)
      }
    })
    .on('pointermove', function (event) {
      const rect = wrap.value.getBoundingClientRect()
      tip.value = { ...tip.value, x: event.clientX - rect.left + 12, y: event.clientY - rect.top - 8 }
    })
    .on('pointerleave', function (event, d) {
      d3.select(this).attr('opacity', d.metric.key === 'recall' ? 1 : d.metric.key === 'mrr' ? 0.78 : 0.58)
      tip.value = { ...tip.value, show: false }
    })
    .transition()
    .duration(700)
    .ease(d3.easeCubicOut)
    .attr('y', (d) => y(d.value))
    .attr('height', (d) => innerH - y(d.value))

  const legend = svg.append('g').attr('transform', `translate(${margin.left}, ${height - 16})`)
  metrics.forEach((m, i) => {
    const lg = legend.append('g').attr('transform', `translate(${i * 92}, 0)`)
    lg.append('rect').attr('width', 10).attr('height', 10).attr('rx', 2).attr('fill', '#1f6f62').attr('opacity', m.key === 'recall' ? 1 : m.key === 'mrr' ? 0.78 : 0.58)
    lg.append('text')
      .attr('x', 14)
      .attr('y', 9)
      .attr('fill', '#3d5263')
      .attr('font-size', 11)
      .attr('font-family', 'Outfit, sans-serif')
      .text(m.label)
  })
}

onMounted(() => {
  draw()
  ro = new ResizeObserver(() => draw())
  if (wrap.value) ro.observe(wrap.value)
})

onBeforeUnmount(() => {
  if (ro) ro.disconnect()
})

watch(() => props.rows, draw, { deep: true })
</script>

<style scoped>
.chart {
  position: relative;
  width: 100%;
}
.chart-svg {
  display: block;
  width: 100%;
  height: auto;
}
.chart-tip {
  position: absolute;
  pointer-events: none;
  background: #12202c;
  color: #fff;
  border-radius: 8px;
  padding: 0.35rem 0.5rem;
  font-size: 0.75rem;
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  box-shadow: 0 8px 18px rgba(18, 32, 44, 0.2);
  z-index: 2;
}
</style>
