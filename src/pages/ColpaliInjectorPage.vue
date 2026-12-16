<template>
  <q-page padding class="colpali-page">
    <AnswerFirstArticle
      eyebrow="Project hub"
      title="ColPali injector"
      :answer="answer"
      :faq="faq"
    >
      <p class="hub-summary">
        Go injector for ColPali page retrieval, scored next to Red Hat Docs2DB. Numbers on this page are copied from the public README and RESULTS brief.
      </p>

      <div class="hub-ctas">
        <q-btn color="primary" unelevated no-caps label="Source" :href="COLPALI_REPO" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="RESULTS.md" :href="COLPALI_RESULTS_MD" target="_blank" rel="noopener" />
        <q-btn outline color="primary" no-caps label="PLANS.md" :href="COLPALI_PLANS_MD" target="_blank" rel="noopener" />
        <q-btn flat no-caps to="/projects/ai-ml" label="AI/ML lane" />
      </div>

      <section class="dasm-panel">
        <h2 class="hub-h2">How a question is ranked</h2>
        <p class="hub-body">
          ColPali stays in one Python process on the GPU. The injector renders a page, asks that process for a multivector, and stores it in Qdrant.
          Docling splits the page into text chunks. Granite embeds those chunks in Postgres. A question gets three ranked lists — the picture, English full-text, and the Granite vector — and reciprocal rank fusion (k=60) merges them.
          Docs2DB is the upstream text pipeline, run unchanged on the same PDFs. Video and audio stay on the injector side.
        </p>
        <ColpaliArch />
      </section>

      <section class="dasm-panel">
        <div class="block-head">
          <h2 class="hub-h2">{{ wiring.title }}</h2>
          <span class="chip">0.0.1 fixture</span>
        </div>
        <p class="hub-body">{{ wiring.caption }}</p>
        <ColpaliMetricChart :rows="wiring.rows" title="Wiring check metrics" />
        <MetricTable :rows="wiring.rows" show-device />
      </section>

      <section class="dasm-panel">
        <div class="block-head">
          <h2 class="hub-h2">{{ corpus.title }}</h2>
          <span class="chip">0.0.2</span>
        </div>
        <p class="hub-body">{{ corpus.caption }}</p>
        <ColpaliMetricChart :rows="corpus.rows" title="Corpus v1 metrics" />
        <h3 class="hub-h3">Query latency</h3>
        <ColpaliLatencyChart :rows="corpus.rows" />
        <MetricTable :rows="corpus.rows" show-latency />
        <ul class="note-list">
          <li v-for="n in corpus.notes" :key="n">{{ n }}</li>
        </ul>
      </section>

      <section class="dasm-panel">
        <div class="block-head">
          <h2 class="hub-h2">{{ media.title }}</h2>
          <span class="chip">Injector only</span>
        </div>
        <p class="hub-body">{{ media.caption }}</p>
        <div class="media-hits">
          <article v-for="row in media.rows" :key="row.question" class="media-hit">
            <div class="media-hit__q">{{ row.question }}</div>
            <div class="media-hit__a">{{ row.hit }}</div>
          </article>
        </div>
        <p class="hub-body">{{ media.note }}</p>
      </section>

      <section class="dasm-panel dasm-panel--wait">
        <div class="block-head">
          <h2 class="hub-h2">{{ openRag.title }}</h2>
          <span class="chip chip--wait">{{ openRag.status }}</span>
        </div>
        <p class="hub-body">{{ openRag.caption }}</p>
        <ul class="note-list">
          <li v-for="f in openRag.facts" :key="f">{{ f }}</li>
        </ul>
      </section>

      <section class="dasm-panel">
        <div class="block-head">
          <h2 class="hub-h2">Next work</h2>
          <span class="chip">{{ nextWork.title }}</span>
        </div>
        <p class="hub-body">{{ nextWork.caption }}</p>
      </section>
    </AnswerFirstArticle>
  </q-page>
</template>

<script setup>
import AnswerFirstArticle from 'src/components/AnswerFirstArticle.vue'
import ColpaliArch from 'src/components/ColpaliArch.vue'
import ColpaliMetricChart from 'src/components/ColpaliMetricChart.vue'
import ColpaliLatencyChart from 'src/components/ColpaliLatencyChart.vue'
import MetricTable from 'src/components/ColpaliMetricTable.vue'
import {
  COLPALI_PLANS_MD,
  COLPALI_REPO,
  COLPALI_RESULTS_MD,
  corpus,
  faq,
  media,
  nextWork,
  openRag,
  wiring
} from 'src/data/colpaliResults'
import { SITE } from 'src/data/hubs'
import { useSeo } from 'src/composables/useSeo'

const answer =
  'The ColPali injector ranks PDF pages with a picture embedding, English full-text, and a Granite vector, then fuses those lists. Published checks are a three-page wiring fixture, a 30-page synthetic corpus next to Docs2DB, and a short H.264 clip. Open RAG Bench has no published score yet.'

useSeo({
  title: 'ColPali injector',
  description:
    'ColPali + Docling + Granite hybrid retrieval, with published wiring, corpus-v1, and media checks beside Docs2DB.',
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
.dasm-panel--wait {
  border-style: dashed;
}
</style>
