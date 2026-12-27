<template>
  <div class="flow" role="img" :aria-label="ariaLabel">
    <svg viewBox="0 0 920 300" class="flow-svg" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <pattern id="liveGrid" width="20" height="20" patternUnits="userSpaceOnUse">
          <path d="M 20 0 L 0 0 0 20" fill="none" stroke="rgba(31, 111, 98, 0.07)" stroke-width="1" />
        </pattern>
        <marker id="liveArr" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
          <path d="M0,0 L7,3.5 L0,7 Z" fill="#1f6f62" />
        </marker>
        <marker id="liveArrPurple" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto">
          <path d="M0,0 L7,3.5 L0,7 Z" fill="#976eb0" />
        </marker>
        <linearGradient id="liveHub" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#1f6f62" />
          <stop offset="100%" stop-color="#2f8f7d" />
        </linearGradient>
      </defs>
      <rect width="920" height="300" fill="url(#liveGrid)" />
      <rect x="14" y="12" width="892" height="276" rx="16" fill="#fbfcfe" stroke="#1d2b36" stroke-width="2" />

      <text x="32" y="38" class="t-host">LIVE FOLDER · 0.0.4</text>
      <text x="210" y="38" class="t-muted">drop → watch → embed as it lands → search while ingest runs · 127.0.0.1 only</text>

      <g v-for="n in nodes" :key="n.id">
        <rect
          :x="n.x"
          :y="n.y"
          :width="n.w"
          :height="n.h"
          rx="10"
          :fill="n.fill"
          :stroke="n.stroke"
          stroke-width="1.4"
          :stroke-dasharray="n.dashed ? '5 4' : null"
        />
        <text :x="n.x + n.w / 2" :y="n.y + 21" text-anchor="middle" :class="n.dark ? 't-on-dark' : 't-label'">{{ n.title }}</text>
        <text
          v-for="(line, i) in n.lines"
          :key="line"
          :x="n.x + n.w / 2"
          :y="n.y + 37 + i * 14"
          text-anchor="middle"
          :class="n.dark ? 't-on-dark-xs' : 't-sub'"
        >
          {{ line }}
        </text>
      </g>

      <g v-for="(d, i) in doors" :key="d">
        <rect :x="770" :y="54 + i * 22" width="118" height="18" rx="9" fill="#f3eef8" stroke="#976eb0" stroke-width="1" />
        <text :x="829" :y="67 + i * 22" text-anchor="middle" class="t-door">{{ d }}</text>
      </g>

      <path d="M107 120 V 146" stroke="#1f6f62" stroke-width="2" marker-end="url(#liveArr)" />
      <path d="M182 176 H 214" stroke="#1f6f62" stroke-width="2" marker-end="url(#liveArr)" />
      <path d="M358 176 H 390" stroke="#1f6f62" stroke-width="2" marker-end="url(#liveArr)" />
      <path d="M556 176 H 586" stroke="#1f6f62" stroke-width="2" marker-end="url(#liveArr)" />
      <path d="M730 176 H 764" stroke="#976eb0" stroke-width="2" marker-end="url(#liveArrPurple)" />
      <path d="M829 142 V 148" stroke="#976eb0" stroke-width="2" />
      <path
        d="M182 92 C 460 92, 640 129, 766 129"
        fill="none"
        stroke="#976eb0"
        stroke-width="1.4"
        stroke-dasharray="4 4"
        marker-end="url(#liveArrPurple)"
      />
      <text x="420" y="78" text-anchor="middle" class="t-muted">question box → gateway POST /search</text>

      <text x="288" y="222" text-anchor="middle" class="t-muted">finished file → inbox/done</text>
      <text x="288" y="237" text-anchor="middle" class="t-muted">delete → points + chunks removed</text>
    </svg>
  </div>
</template>

<script setup>
const ariaLabel =
  'ColPali injector 0.0.4 live folder: a drop page or the inbox folder feeds the watcher, which embeds pages and frames with ColPali, Docling, Granite, and Whisper into the live Qdrant collection and colpali_live database. Search through the CLI, gateway, colpali-mcp, or the drop page reads those live stores while ingest is still running. The Open RAG stores stay unchanged.'

const doors = ['CLI search', 'POST /search', 'colpali-mcp search', 'drop page']

const nodes = [
  { id: 'page', x: 32, y: 56, w: 150, h: 64, title: 'Drop page', lines: ['127.0.0.1:8000', 'POST /drop'], fill: '#12202c', stroke: '#12202c', dark: true },
  { id: 'inbox', x: 32, y: 148, w: 150, h: 56, title: 'Inbox folder', lines: ['~/.local/share/', 'colpali-injector/inbox'], fill: '#eef6f3', stroke: '#1f6f62' },
  { id: 'watch', x: 216, y: 150, w: 142, h: 52, title: 'Watcher', lines: ['watch.service · user'], fill: '#eef2f5', stroke: '#5a7386' },
  { id: 'embed', x: 392, y: 132, w: 164, h: 88, title: 'Embed as it lands', lines: ['ColPali · page or frame', 'Docling OCR → Granite', 'Whisper transcript (CPU)'], fill: 'url(#liveHub)', stroke: '#1f6f62', dark: true },
  { id: 'live', x: 588, y: 150, w: 142, h: 52, title: 'Live stores', lines: ['Qdrant live · colpali_live'], fill: '#e7f4f1', stroke: '#2f8f7d' },
  { id: 'openrag', x: 588, y: 232, w: 142, h: 44, title: 'Open RAG stores', lines: ['pages · colpali — unchanged'], fill: '#fbfcfe', stroke: '#8a9aa8', dashed: true },
  { id: 'search', x: 766, y: 150, w: 126, h: 52, title: 'search', lines: ['fused · snippet · ts'], fill: '#f3eef8', stroke: '#976eb0' }
]
</script>

<style scoped>
.flow {
  overflow-x: auto;
}
.flow-svg {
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
.t-door {
  font-size: 10px;
  font-weight: 600;
  fill: #5b3d72;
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
