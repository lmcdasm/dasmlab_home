<template>
  <q-page padding class="colpali-page">
    <AnswerFirstArticle
      eyebrow="Project hub"
      title="ColPali injector"
      :answer="answer"
      :faq="faq"
    >
      <p class="hub-summary">
        Go injector for ColPali page retrieval, scored next to Red Hat Docs2DB. Numbers on this page are copied from the public README and RESULTS brief, including the 0.0.3 Stage A tables.
      </p>

      <div class="hub-ctas">
        <q-btn color="primary" unelevated no-caps label="Source" :href="COLPALI_REPO" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="0.0.3 release" :href="COLPALI_RELEASE_003" target="_blank" rel="noopener" />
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
              <li>Wiring, Corpus v1, Media, and Open RAG Stage A are separate published checks.</li>
              <li>0.0.3 Stage A is live. 0.0.3-B (full 1,000 papers) is still ingesting and has no table yet.</li>
              <li>0.0.4 remains next work: drop folder, live index, and a local search tool.</li>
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
              <span class="chip">{{ openRag.chip }}</span>
            </div>
            <p class="hub-body">{{ openRag.caption }}</p>
            <p class="hub-body status-line">{{ openRag.status }}</p>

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

            <template v-if="openRagView === 'document'">
              <h3 class="hub-h3">{{ openRag.document.title }}</h3>
              <p class="hub-body">{{ openRag.document.caption }}</p>
              <ColpaliMetricChart :rows="openRag.document.chartRows" title="Open RAG Stage A document score (all)" />
              <OpenRagTable :sources="openRag.document.sources" />
            </template>
            <template v-else>
              <h3 class="hub-h3">{{ openRag.page.title }}</h3>
              <p class="hub-body">{{ openRag.page.caption }}</p>
              <ColpaliMetricChart :rows="openRag.page.chartRows" title="Open RAG Stage A page score (all)" />
              <OpenRagTable :sources="openRag.page.sources" />
            </template>

            <h3 class="hub-h3">Query latency</h3>
            <p class="hub-body">{{ openRag.latency.caption }}</p>
            <ColpaliLatencyChart :rows="openRag.latency.rows" />
            <ul class="note-list">
              <li
                v-for="row in openRag.latency.rows.filter((r) => r.p50 != null)"
                :key="row.id"
              >
                {{ row.name }}: p50 {{ row.p50 }} ms / p95 {{ row.p95 }} ms
              </li>
              <li v-for="n in openRag.latency.notes" :key="n">{{ n }}</li>
            </ul>

            <section class="wait-panel">
              <div class="block-head">
                <h3 class="hub-h3">{{ openRag.stageB.title }}</h3>
                <span class="chip chip--wait">{{ openRag.stageB.status }}</span>
              </div>
              <p class="hub-body">{{ openRag.stageB.caption }}</p>
              <ul class="note-list">
                <li v-for="f in openRag.stageB.facts" :key="f">{{ f }}</li>
              </ul>
            </section>
          </q-tab-panel>

          <q-tab-panel name="next" class="results-panel">
            <div class="block-head">
              <h2 class="hub-h2">Next work</h2>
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
import { ref } from 'vue'
import AnswerFirstArticle from 'src/components/AnswerFirstArticle.vue'
import ColpaliArch from 'src/components/ColpaliArch.vue'
import ColpaliMetricChart from 'src/components/ColpaliMetricChart.vue'
import ColpaliLatencyChart from 'src/components/ColpaliLatencyChart.vue'
import MetricTable from 'src/components/ColpaliMetricTable.vue'
import OpenRagTable from 'src/components/ColpaliOpenRagTable.vue'
import {
  COLPALI_PLANS_MD,
  COLPALI_RELEASE_003,
  COLPALI_REPO,
  COLPALI_RESULTS_MD,
  COLPALI_SPEED_MD,
  RESULT_TABS,
  corpus,
  faq,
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

const answer =
  'The ColPali injector ranks PDF pages with a picture embedding, English full-text, and a Granite vector, then fuses those lists. Published checks are a three-page wiring fixture, a 30-page synthetic corpus next to Docs2DB, a short H.264 clip, and Open RAG Bench Stage A (0.0.3). The full 1,000-paper Stage B run has no published score yet.'

useSeo({
  title: 'ColPali injector',
  description:
    'ColPali + Docling + Granite hybrid retrieval, with published wiring, corpus-v1, media, and Open RAG Bench Stage A scores beside Docs2DB.',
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
.chip--wait {
  background: rgba(196, 123, 43, 0.16);
  color: #8a5418;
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
.score-toggle {
  margin: 0.25rem 0 0.75rem;
  border: 1px solid rgba(31, 111, 98, 0.22);
  border-radius: 10px;
  overflow: hidden;
}
.wait-panel {
  margin-top: 1.1rem;
  padding: 0.85rem;
  border: 1px dashed rgba(196, 123, 43, 0.45);
  border-radius: 12px;
  background: rgba(255, 250, 242, 0.7);
}
</style>
