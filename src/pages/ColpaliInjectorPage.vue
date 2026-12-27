<template>
  <q-page padding class="colpali-page">
    <AnswerFirstArticle
      eyebrow="Project hub"
      title="ColPali injector"
      :answer="answer"
      :faq="faq"
    >
      <p class="hub-summary">
        Go injector for ColPali page retrieval, scored next to Red Hat Docs2DB. Numbers on this page are copied from the public README and RESULTS brief, including the 0.0.3 Stage A and 0.0.3-b full-set tables and the 0.0.4 live folder.
      </p>

      <div class="hub-ctas">
        <q-btn color="primary" unelevated no-caps label="Source" :href="COLPALI_REPO" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="0.0.4 release" :href="COLPALI_RELEASE_004" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="0.0.3-b results" :href="COLPALI_RELEASE_003B" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="RESULTS.md" :href="COLPALI_RESULTS_MD" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="PLANS.md" :href="COLPALI_PLANS_MD" target="_blank" rel="noopener" />
        <q-btn flat no-caps to="/projects/ai-ml" label="AI/ML lane" />
      </div>

      <div class="results-shell dasm-panel">
        <q-tabs
          v-model="activeTab"
          dense
          align="left"
          class="results-tabs"
          active-color="primary"
          indicator-color="primary"
          outside-arrows
          mobile-arrows
        >
          <q-tab
            v-for="tab in RESULT_TABS"
            :key="tab.name"
            :name="tab.name"
            :label="tab.label"
            class="results-tab"
            no-caps
          />
        </q-tabs>

        <q-tab-panels v-model="activeTab" animated class="results-panels">
          <q-tab-panel name="overview" class="results-panel">
            <h2 class="hub-h2">How a question is ranked</h2>
            <p class="hub-body">
              ColPali stays in one Python process on the GPU. The injector renders a page, asks that process for a multivector, and stores it in Qdrant.
              Docling splits the page into text chunks. Granite embeds those chunks in Postgres. A question gets three ranked lists — the picture, English full-text, and the Granite vector — and reciprocal rank fusion (k=60) merges them.
              Docs2DB is the upstream text pipeline, run unchanged on the same PDFs. Video and audio stay on the injector side.
            </p>
            <ColpaliArch />
            <ul class="note-list">
              <li>0.0.4 adds the live folder: drop a PDF, a still, or a video, and search it while ingest is still running — from the CLI, the gateway, an MCP client, or a loopback drop page.</li>
              <li>Wiring, Corpus v1, Media, and Open RAG Bench are separate published checks.</li>
              <li>Open RAG has two published index sizes: Stage A (80 papers, 0.0.3) and the full set (1,000 papers, 0.0.3-b). 0.0.4 did not rescore it.</li>
            </ul>
          </q-tab-panel>

          <q-tab-panel name="live" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">{{ live.title }}</h2>
              <span class="chip">{{ live.chip }}</span>
            </div>
            <p class="hub-body">{{ live.caption }}</p>
            <p class="hub-body status-line">
              {{ live.status }} ·
              <a :href="COLPALI_RELEASE_004_MD" target="_blank" rel="noopener">release note</a> ·
              <a :href="COLPALI_REVIEW_004_MD" target="_blank" rel="noopener">lab record</a>
            </p>

            <ColpaliLiveFlow />

            <div class="feature-grid">
              <article v-for="f in live.features" :key="f.id" class="feature-card">
                <q-icon :name="featureIcons[f.id]" size="22px" color="primary" />
                <h3 class="feature-card__title">{{ f.title }}</h3>
                <p class="feature-card__body">{{ f.body }}</p>
              </article>
            </div>

            <h3 class="hub-h3">Load it beside the RHEL MCP server</h3>
            <pre class="code-block"><code>{{ live.gooseSnippet }}</code></pre>

            <h3 class="hub-h3">{{ live.frameBudget.title }}</h3>
            <div class="budget-row">
              <article v-for="r in live.frameBudget.rules" :key="r.id" class="budget-card">
                <div class="budget-card__when">{{ r.when }}</div>
                <div class="budget-card__rate">{{ r.rate }}</div>
                <div class="budget-card__cap">{{ r.cap }}</div>
              </article>
            </div>
            <p class="hub-body">{{ live.frameBudget.caption }}</p>

            <h3 class="hub-h3">{{ live.gate.title }}</h3>
            <p class="hub-body">{{ live.gate.caption }}</p>
            <ColpaliLiveGate :rows="live.gate.rows" :lists="live.gate.lists" :target="live.gate.target" />
            <ul class="note-list">
              <li v-for="n in live.gate.notes" :key="n">{{ n }}</li>
            </ul>

            <h3 class="hub-h3">{{ live.parity.title }}</h3>
            <p class="hub-body">{{ live.parity.caption }}</p>
            <div class="parity-wrap">
              <table class="parity-table">
                <thead>
                  <tr>
                    <th scope="col">Question</th>
                    <th v-for="c in live.parity.columns" :key="c" scope="col">{{ c }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in live.parity.rows" :key="row.question">
                    <th scope="row">{{ row.question }}</th>
                    <td v-for="c in live.parity.columns" :key="c">{{ row.hit }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p class="hub-body q-mt-sm">{{ live.parity.note }}</p>

            <h3 class="hub-h3">Live search latency</h3>
            <p class="hub-body">{{ live.latency.caption }}</p>
            <ColpaliLatencyChart :rows="live.latency.rows" />
            <ul class="note-list">
              <li v-for="row in live.latency.rows" :key="row.id">
                {{ row.name }}: p50 {{ row.p50 }} ms / p95 {{ row.p95 }} ms
              </li>
            </ul>

            <h3 class="hub-h3">Other checks in the lab record</h3>
            <ul class="note-list">
              <li v-for="n in live.checks" :key="n">{{ n }}</li>
            </ul>

            <h3 class="hub-h3">What this run learned</h3>
            <ul class="note-list">
              <li v-for="n in live.learned" :key="n">{{ n }}</li>
            </ul>
          </q-tab-panel>

          <q-tab-panel name="wiring" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">{{ wiring.title }}</h2>
              <span class="chip">{{ wiring.chip }}</span>
            </div>
            <p class="hub-body">{{ wiring.caption }}</p>
            <ColpaliMetricChart :rows="wiring.rows" title="Wiring check metrics" />
            <MetricTable :rows="wiring.rows" show-device />
          </q-tab-panel>

          <q-tab-panel name="corpus" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">{{ corpus.title }}</h2>
              <span class="chip">{{ corpus.chip }}</span>
            </div>
            <p class="hub-body">{{ corpus.caption }}</p>
            <ColpaliMetricChart :rows="corpus.rows" title="Corpus v1 metrics" />
            <h3 class="hub-h3">Query latency</h3>
            <ColpaliLatencyChart :rows="corpus.rows" />
            <MetricTable :rows="corpus.rows" show-latency />
            <ul class="note-list">
              <li v-for="n in corpus.notes" :key="n">{{ n }}</li>
            </ul>
          </q-tab-panel>

          <q-tab-panel name="media" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">{{ media.title }}</h2>
              <span class="chip">{{ media.chip }}</span>
            </div>
            <p class="hub-body">{{ media.caption }}</p>
            <div class="media-hits">
              <article v-for="row in media.rows" :key="row.question" class="media-hit">
                <div class="media-hit__q">{{ row.question }}</div>
                <div class="media-hit__a">{{ row.hit }}</div>
              </article>
            </div>
            <p class="hub-body">{{ media.note }}</p>
          </q-tab-panel>

          <q-tab-panel name="open-rag" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">{{ openRag.title }}</h2>
              <span class="chip">{{ stage.chip }}</span>
            </div>

            <div class="toggle-row">
              <q-btn-toggle
                v-model="openRagStage"
                class="score-toggle"
                toggle-color="primary"
                unelevated
                no-caps
                :options="openRag.stages.map((s) => ({ label: s.label, value: s.id }))"
              />
              <q-btn-toggle
                v-model="openRagView"
                class="score-toggle"
                toggle-color="primary"
                unelevated
                no-caps
                :options="[
                  { label: 'Document score', value: 'document' },
                  { label: 'Page score', value: 'page' }
                ]"
              />
            </div>

            <p class="hub-body">{{ stage.caption }}</p>
            <p class="hub-body status-line">
              {{ stage.status }} ·
              <a :href="stage.releaseUrl" target="_blank" rel="noopener">release notes</a>
            </p>

            <h3 class="hub-h3">{{ openRagView === 'document' ? 'Document score' : 'Page score' }}</h3>
            <p class="hub-body">{{ scoreBlock.caption }}</p>
            <ColpaliMetricChart
              :key="`${stage.id}-${openRagView}`"
              :rows="scoreBlock.chartRows"
              :title="`Open RAG ${stage.label} ${openRagView} score (all)`"
            />
            <OpenRagTable :sources="scoreBlock.sources" />

            <h3 class="hub-h3">Query latency</h3>
            <p class="hub-body">{{ stage.latency.caption }}</p>
            <ColpaliLatencyChart :key="`${stage.id}-latency`" :rows="stage.latency.rows" />
            <ul class="note-list">
              <li
                v-for="row in stage.latency.rows.filter((r) => r.p50 != null)"
                :key="row.id"
              >
                {{ row.name }}: p50 {{ row.p50 }} ms / p95 {{ row.p95 }} ms
              </li>
              <li v-for="n in stage.latency.notes" :key="n">{{ n }}</li>
            </ul>
          </q-tab-panel>

          <q-tab-panel name="next" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">Later work</h2>
              <span class="chip">{{ nextWork.title }}</span>
            </div>
            <p class="hub-body">{{ nextWork.caption }}</p>

            <div class="block-head q-mt-md">
              <h2 class="hub-h2">{{ speedNote.title }}</h2>
              <span class="chip">Explanation</span>
            </div>
            <p class="hub-body">{{ speedNote.caption }}</p>
            <q-btn
              flat
              no-caps
              color="primary"
              :label="speedNote.linkLabel"
              :href="COLPALI_SPEED_MD"
              target="_blank"
              rel="noopener"
            />
          </q-tab-panel>
        </q-tab-panels>
      </div>
    </AnswerFirstArticle>
  </q-page>
</template>

<script setup>
import { computed, ref } from 'vue'
import AnswerFirstArticle from 'src/components/AnswerFirstArticle.vue'
import ColpaliArch from 'src/components/ColpaliArch.vue'
import ColpaliMetricChart from 'src/components/ColpaliMetricChart.vue'
import ColpaliLatencyChart from 'src/components/ColpaliLatencyChart.vue'
import ColpaliLiveFlow from 'src/components/ColpaliLiveFlow.vue'
import ColpaliLiveGate from 'src/components/ColpaliLiveGate.vue'
import MetricTable from 'src/components/ColpaliMetricTable.vue'
import OpenRagTable from 'src/components/ColpaliOpenRagTable.vue'
import {
  COLPALI_PLANS_MD,
  COLPALI_RELEASE_003B,
  COLPALI_RELEASE_004,
  COLPALI_RELEASE_004_MD,
  COLPALI_REVIEW_004_MD,
  COLPALI_REPO,
  COLPALI_RESULTS_MD,
  COLPALI_SPEED_MD,
  RESULT_TABS,
  corpus,
  faq,
  live,
  media,
  nextWork,
  openRag,
  speedNote,
  wiring
} from 'src/data/colpaliResults'
import { SITE } from 'src/data/hubs'
import { useSeo } from 'src/composables/useSeo'

const activeTab = ref('overview')
const openRagView = ref('document')
const openRagStage = ref('full')
const featureIcons = {
  drop: 'file_upload',
  watch: 'visibility',
  upsert: 'bolt',
  stores: 'storage',
  search: 'search',
  mcp: 'extension'
}
const stage = computed(() => openRag.stages.find((s) => s.id === openRagStage.value))
const scoreBlock = computed(() => stage.value[openRagView.value])

const answer =
  'The ColPali injector ranks PDF pages with a picture embedding, English full-text, and a Granite vector, then fuses those lists. Published checks are a three-page wiring fixture, a 30-page synthetic corpus next to Docs2DB, a short H.264 clip, and Open RAG Bench at two sizes: Stage A with 80 papers (0.0.3) and the full 1,000-paper set with 3,045 questions (0.0.3-b). 0.0.4 adds a live folder: drop a PDF, a still, or a video, and search it from the CLI, the gateway, an MCP client, or a loopback page while ingest is still running.'

useSeo({
  title: 'ColPali injector',
  description:
    'ColPali + Docling + Granite hybrid retrieval, with published wiring, corpus-v1, media, and full 1,000-paper Open RAG Bench scores beside Docs2DB, plus a 0.0.4 live folder searchable during ingest.',
  path: '/projects/colpali-go-injector',
  type: 'article',
  faq,
  jsonLd: {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    name: 'ColPali injector',
    description: 'Go ColPali injector and Docs2DB comparison from Technologies DASMLAB Inc.',
    applicationCategory: 'DeveloperApplication',
    url: `${SITE.url}/projects/colpali-go-injector`,
    codeRepository: COLPALI_REPO,
    author: { '@type': 'Organization', name: SITE.legalName, url: SITE.url }
  }
})
</script>

<style scoped>
.colpali-page {
  max-width: 1100px;
  margin: 0 auto;
}
.hub-summary {
  margin: 0;
  color: #4a5d6d;
  line-height: 1.55;
}
.hub-ctas {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.results-shell {
  padding: 0.65rem 0.75rem 0.9rem;
}
.results-tabs {
  border-bottom: 1px solid rgba(31, 111, 98, 0.18);
}
.results-tab {
  font-weight: 650;
  min-height: 2.2rem;
}
.results-panels {
  background: transparent;
}
.results-panel {
  padding: 0.9rem 0.15rem 0.2rem;
}
.hub-h2 {
  margin: 0 0 0.45rem;
  font-family: 'Fraunces', Georgia, serif;
  font-size: 1.25rem;
  color: #12202c;
}
.hub-h3 {
  margin: 1rem 0 0.35rem;
  font-size: 0.95rem;
  color: #1f6f62;
}
.hub-body {
  margin: 0 0 0.75rem;
  color: #3d5263;
  line-height: 1.55;
}
.status-line {
  font-weight: 700;
  color: #1f6f62;
}
.status-line a {
  color: #1f6f62;
}
.block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  flex-wrap: wrap;
}
.chip {
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  padding: 0.22rem 0.5rem;
  border-radius: 999px;
  background: rgba(31, 111, 98, 0.12);
  color: #1f6f62;
}
.note-list {
  margin: 0.75rem 0 0;
  padding-left: 1.1rem;
  color: #3d5263;
  line-height: 1.5;
}
.media-hits {
  display: grid;
  gap: 0.55rem;
}
.media-hit {
  border: 1px solid rgba(31, 111, 98, 0.22);
  border-radius: 12px;
  padding: 0.7rem 0.85rem;
  background: linear-gradient(160deg, #fff, #f3f8f6);
}
.media-hit__q {
  font-weight: 700;
  color: #12202c;
}
.media-hit__a {
  color: #3d5263;
  margin-top: 0.2rem;
}
.feature-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 0.6rem;
  margin: 0.9rem 0 0.3rem;
}
.feature-card {
  border: 1px solid rgba(31, 111, 98, 0.22);
  border-radius: 12px;
  padding: 0.75rem 0.85rem;
  background: linear-gradient(160deg, #fff, #f3f8f6);
}
.feature-card__title {
  margin: 0.35rem 0 0.25rem;
  font-size: 0.95rem;
  font-weight: 700;
  color: #12202c;
}
.feature-card__body {
  margin: 0;
  font-size: 0.86rem;
  color: #3d5263;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.code-block {
  margin: 0 0 0.5rem;
  padding: 0.7rem 0.85rem;
  border-radius: 10px;
  background: #12202c;
  color: #e6f1ee;
  font-size: 0.8rem;
  line-height: 1.5;
  overflow-x: auto;
}
.budget-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 0.6rem;
  margin-bottom: 0.6rem;
}
.budget-card {
  border-radius: 12px;
  padding: 0.7rem 0.85rem;
  background: #eef6f3;
  border: 1px solid rgba(31, 111, 98, 0.22);
}
.budget-card__when {
  font-size: 0.72rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #1f6f62;
}
.budget-card__rate {
  margin-top: 0.2rem;
  font-weight: 700;
  color: #12202c;
}
.budget-card__cap {
  color: #3d5263;
  font-size: 0.86rem;
}
.parity-wrap {
  overflow-x: auto;
}
.parity-table {
  width: 100%;
  min-width: 560px;
  border-collapse: collapse;
  font-size: 0.85rem;
}
.parity-table th,
.parity-table td {
  text-align: left;
  padding: 0.4rem 0.5rem;
  border-bottom: 1px solid rgba(31, 111, 98, 0.14);
}
.parity-table thead th {
  color: #12202c;
}
.parity-table tbody th {
  font-weight: 600;
  color: #3d5263;
}
.parity-table td {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.78rem;
  color: #1f6f62;
}
.toggle-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin: 0.25rem 0 0.75rem;
}
.score-toggle {
  border: 1px solid rgba(31, 111, 98, 0.22);
  border-radius: 10px;
  overflow: hidden;
}
</style>
