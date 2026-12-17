<template>
  <div class="chart" ref="wrap">
    <svg ref="svgEl" class="chart-svg" role="img" :aria-label="ariaLabel" />
    <div v-if="tip.show" class="chart-tip" :style="{ left: tip.x + 'px', top: tip.y + 'px' }">
      <strong>{{ tip.run }}</strong>
      <span>p50 {{ tip.p50 }} ms · p95 {{ tip.p95 }} ms</span>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as d3 from 'd3'
import { RUN_COLORS } from 'src/data/colpaliResults'

const props = defineProps({
  rows: { type: Array, required: true }
})

const wrap = ref(null)
const svgEl = ref(null)
const tip = ref({ show: false, x: 0, y: 0, run: '', p50: '', p95: '' })
let ro = null

const timed = computed(() => props.rows.filter((r) => r.p50 != null && r.p95 != null))

const ariaLabel = computed(() =>
  timed.value.map((r) => `${r.name} p50 ${r.p50} ms p95 ${r.p95} ms`).join('. ')
)

function draw() {
  const el = svgEl.value
  const box = wrap.value
  if (!el || !box) return
  const rows = timed.value
  const width = Math.max(320, box.clientWidth)
  const height = 220
  const margin = { top: 16, right: 16, bottom: 36, left: 48 }
  const innerW = width - margin.left - margin.right
  const innerH = height - margin.top - margin.bottom

  const svg = d3.select(el)
  svg.selectAll('*').remove()
  svg.attr('viewBox', `0 0 ${width} ${height}`).attr('width', width).attr('height', height)
  const g = svg.append('g').attr('transform', `translate(${margin.left},${margin.top})`)

  const x = d3.scaleBand().domain(rows.map((r) => r.name)).range([0, innerW]).padding(0.35)
  const yMax = d3.max(rows, (r) => r.p95) || 1
  const y = d3.scaleLinear().domain([0, yMax * 1.15]).nice().range([innerH, 0])

  g.append('g')
    .call(d3.axisLeft(y).ticks(4).tickSize(-innerW).tickFormat(''))
    .selectAll('line')
    .attr('stroke', 'rgba(31, 111, 98, 0.12)')
  g.select('.domain').remove()

  g.append('g')
    .attr('transform', `translate(0,${innerH})`)
    .call(d3.axisBottom(x).tickSize(0))
    .selectAll('text')
    .attr('fill', '#3d5263')
    .attr('font-size', 11)
    .attr('font-family', 'Outfit, sans-serif')

  g.append('g')
    .call(d3.axisLeft(y).ticks(4).tickFormat((d) => `${d}`))
    .selectAll('text')
    .attr('fill', '#5a7386')
    .attr('font-size', 11)
    .attr('font-family', 'Outfit, sans-serif')

  const bars = g
    .selectAll('.lat')
    .data(rows)
    .join('g')
    .attr('class', 'lat')
    .attr('transform', (d) => `translate(${x(d.name)},0)`)

  bars
    .append('rect')
    .attr('x', 0)
    .attr('width', x.bandwidth())
    .attr('rx', 5)
    .attr('fill', (d) => RUN_COLORS[d.id] || '#1f6f62')
    .attr('y', innerH)
    .attr('height', 0)
    .on('pointerenter', function (event, d) {
      const rect = wrap.value.getBoundingClientRect()
      tip.value = {
        show: true,
        x: event.clientX - rect.left + 12,
        y: event.clientY - rect.top - 8,
        run: d.name,
        p50: d.p50,
        p95: d.p95
      }
    })
    .on('pointermove', function (event) {
      const rect = wrap.value.getBoundingClientRect()
      tip.value = { ...tip.value, x: event.clientX - rect.left + 12, y: event.clientY - rect.top - 8 }
    })
    .on('pointerleave', () => {
      tip.value = { ...tip.value, show: false }
    })
    .transition()
    .duration(700)
    .ease(d3.easeCubicOut)
    .attr('y', (d) => y(d.p95))
    .attr('height', (d) => innerH - y(d.p95))

  bars
    .append('line')
    .attr('x1', x.bandwidth() * 0.18)
    .attr('x2', x.bandwidth() * 0.82)
    .attr('stroke', '#fff')
    .attr('stroke-width', 2)
    .attr('y1', innerH)
    .attr('y2', innerH)
    .transition()
    .duration(700)
    .ease(d3.easeCubicOut)
    .attr('y1', (d) => y(d.p50))
    .attr('y2', (d) => y(d.p50))

  svg
    .append('text')
    .attr('x', margin.left)
    .attr('y', height - 6)
    .attr('fill', '#5a7386')
    .attr('font-size', 11)
    .attr('font-family', 'Outfit, sans-serif')
    .text(
      rows.some((r) => r.id === 'docs2db' && r.p50 == null)
        ? 'Bar = p95 ms · white mark = p50 ms. Docs2DB latency was not recorded.'
        : 'Bar = p95 ms · white mark = p50 ms.'
    )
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
  z-index: 2;
}
</style>
