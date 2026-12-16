<template>
  <div class="arch" role="img" :aria-label="ariaLabel">
    <svg viewBox="0 0 920 280" class="arch-svg" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <pattern id="colpaliGrid" width="20" height="20" patternUnits="userSpaceOnUse">
          <path d="M 20 0 L 0 0 0 20" fill="none" stroke="rgba(31, 111, 98, 0.07)" stroke-width="1" />
        </pattern>
        <marker id="colpaliArr" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
          <path d="M0,0 L7,3.5 L0,7 Z" fill="#1f6f62" />
        </marker>
        <linearGradient id="colpaliHub" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#1f6f62" />
          <stop offset="100%" stop-color="#2f8f7d" />
        </linearGradient>
      </defs>
      <rect width="920" height="280" fill="url(#colpaliGrid)" />
      <rect x="14" y="12" width="892" height="256" rx="16" fill="#fbfcfe" stroke="#1d2b36" stroke-width="2" />

      <text x="32" y="38" class="t-host">INGEST AND RETRIEVE</text>
      <text x="250" y="38" class="t-muted">page picture · Docling chunks · three ranked lists · RRF k=60</text>

      <g v-for="n in nodes" :key="n.id">
        <rect :x="n.x" :y="n.y" :width="n.w" :height="n.h" rx="10" :fill="n.fill" :stroke="n.stroke" stroke-width="1.4" />
        <text :x="n.x + n.w / 2" :y="n.y + 22" text-anchor="middle" :class="n.dark ? 't-on-dark' : 't-label'">{{ n.title }}</text>
        <text :x="n.x + n.w / 2" :y="n.y + 38" text-anchor="middle" :class="n.dark ? 't-on-dark-xs' : 't-sub'">{{ n.sub }}</text>
      </g>

      <path d="M168 118 H 198" stroke="#1f6f62" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M318 118 H 348" stroke="#1f6f62" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M468 92 C 500 92, 500 68, 528 68" fill="none" stroke="#1f6f62" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M468 118 H 528" stroke="#1f6f62" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M468 144 C 500 144, 500 168, 528 168" fill="none" stroke="#1f6f62" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M668 68 C 700 68, 700 110, 728 118" fill="none" stroke="#976eb0" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M668 118 H 728" stroke="#976eb0" stroke-width="2" marker-end="url(#colpaliArr)" />
      <path d="M668 168 C 700 168, 700 126, 728 118" fill="none" stroke="#976eb0" stroke-width="2" marker-end="url(#colpaliArr)" />
    </svg>
  </div>
</template>

<script setup>
const ariaLabel =
  'ColPali injector: PDF page to ColPali, Docling, and Granite; visual, text, and dense lists fused with reciprocal rank fusion.'

const nodes = [
  { id: 'pdf', x: 32, y: 92, w: 136, h: 52, title: 'PDF / frame', sub: 'Poppler render', fill: '#12202c', stroke: '#12202c', dark: true },
  { id: 'colpali', x: 198, y: 92, w: 120, h: 52, title: 'ColPali', sub: 'GPU multivector', fill: 'url(#colpaliHub)', stroke: '#1f6f62', dark: true },
  { id: 'stores', x: 348, y: 92, w: 120, h: 52, title: 'Qdrant + PG', sub: 'MaxSim · FTS · 384-d', fill: '#eef6f3', stroke: '#1f6f62' },
  { id: 'vis', x: 528, y: 48, w: 140, h: 44, title: 'Visual list', sub: 'Qdrant MaxSim', fill: '#e8f3f0', stroke: '#1f6f62' },
  { id: 'txt', x: 528, y: 100, w: 140, h: 44, title: 'Text list', sub: 'English full-text', fill: '#eef2f5', stroke: '#5a7386' },
  { id: 'den', x: 528, y: 152, w: 140, h: 44, title: 'Dense list', sub: 'Granite 30M GPU', fill: '#e7f4f1', stroke: '#2f8f7d' },
  { id: 'rrf', x: 728, y: 92, w: 150, h: 52, title: 'Fused list', sub: 'RRF k=60', fill: '#f3eef8', stroke: '#976eb0' }
]
</script>

<style scoped>
.arch {
  overflow-x: auto;
}
.arch-svg {
  width: 100%;
  min-width: 640px;
  height: auto;
  display: block;
}
.t-host {
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.12em;
  fill: #1f6f62;
  font-family: 'Outfit', sans-serif;
}
.t-muted {
  font-size: 11px;
  fill: #5a7386;
  font-family: 'Outfit', sans-serif;
}
.t-label {
  font-size: 12px;
  font-weight: 700;
  fill: #12202c;
  font-family: 'Outfit', sans-serif;
}
.t-sub {
  font-size: 10px;
  fill: #5a7386;
  font-family: 'Outfit', sans-serif;
}
.t-on-dark {
  font-size: 12px;
  font-weight: 700;
  fill: #fff;
  font-family: 'Outfit', sans-serif;
}
.t-on-dark-xs {
  font-size: 10px;
  fill: rgba(255, 255, 255, 0.82);
  font-family: 'Outfit', sans-serif;
}
</style>
