/**
 * Published ColPali injector scores.
 * Copy of dasmlab/colpali-go-injector README + docs/RESULTS.md.
 * Do not add a number that those files do not already print.
 */

export const COLPALI_REPO = 'https://github.com/dasmlab/colpali-go-injector'
export const COLPALI_RESULTS_MD = `${COLPALI_REPO}/blob/main/docs/RESULTS.md`
export const COLPALI_PLANS_MD = `${COLPALI_REPO}/blob/main/PLANS.md`
export const COLPALI_README = `${COLPALI_REPO}/blob/main/README.md`

export const METRIC_KEYS = [
  { key: 'recall', label: 'Recall@5' },
  { key: 'mrr', label: 'MRR' },
  { key: 'ndcg', label: 'nDCG@5' }
]

export const RUN_COLORS = {
  visual: '#1f6f62',
  text: '#5a7386',
  dense: '#2f8f7d',
  fused: '#976eb0',
  docs2db: '#c47b2b'
}

export const wiring = {
  id: 'wiring',
  title: 'Wiring check',
  caption:
    'lab-notes.pdf, three pages, three questions, 2026-12-16. Each question uses words from one page. A hit counts when the document and the page match. Every labeled page was first. That shows the pipes connect. Dense is Granite 30M on the GPU. Docs2DB Granite ran on CPU.',
  rows: [
    {
      id: 'visual',
      name: 'Injector visual',
      ranks: 'ColPali multivectors, Qdrant MaxSim',
      device: 'GPU, RTX 3060, 4-bit',
      recall: 1,
      mrr: 1,
      ndcg: 1
    },
    {
      id: 'text',
      name: 'Injector text',
      ranks: 'Postgres English full-text',
      device: 'CPU',
      recall: 1,
      mrr: 1,
      ndcg: 1
    },
    {
      id: 'dense',
      name: 'Injector dense',
      ranks: 'Granite embedding 30M, 384-d',
      device: 'GPU, beside ColPali',
      recall: 1,
      mrr: 1,
      ndcg: 1
    },
    {
      id: 'fused',
      name: 'Injector fused',
      ranks: 'Reciprocal rank fusion, k=60',
      device: 'GPU and CPU',
      recall: 1,
      mrr: 1,
      ndcg: 1
    },
    {
      id: 'docs2db',
      name: 'Docs2DB',
      ranks: 'Docling, Granite 30M, pgvector, rerank',
      device: 'CPU',
      recall: 1,
      mrr: 1,
      ndcg: 1
    }
  ]
}

export const corpus = {
  id: 'corpus',
  title: 'Corpus v1',
  caption:
    'benchmarks/fixtures/corpus-v1/: six synthetic PDFs, 30 pages, 20 questions. Twelve questions ask about a sentence. Eight ask about a mark on a figure. lab-notes.pdf is not in this average. Docs2DB does not see the video clip. Injector Granite is on the GPU. Docs2DB Granite is on CPU.',
  notes: [
    'Full-text keeps a page only when the English query matches, which is why text recall is 0.350. The dense list still names most of those pages.',
    'Visual recall is 1.000. The starred-switch question was not the first visual hit, which is the 0.967 MRR.',
    'Fusion recall is 1.000. On a few figure questions the other lists pulled a different page into first place.',
    'Docs2DB recall is 0.950. The tallest-bar question was not in its top 5. The red-row question ranked a sentence that names the hosts ahead of the figure. Its ingest of the six PDFs took 48 seconds.',
    'The injector embedded the prose PDFs at about 0.7 pages/sec and the figure PDFs at about 0.2 pages/sec on this machine.'
  ],
  rows: [
    {
      id: 'visual',
      name: 'Injector visual',
      recall: 1,
      mrr: 0.967,
      ndcg: 0.975,
      p50: 50,
      p95: 52
    },
    {
      id: 'text',
      name: 'Injector text',
      recall: 0.35,
      mrr: 0.35,
      ndcg: 0.35,
      p50: 1,
      p95: 1
    },
    {
      id: 'dense',
      name: 'Injector dense',
      recall: 0.9,
      mrr: 0.882,
      ndcg: 0.882,
      p50: 7,
      p95: 7
    },
    {
      id: 'fused',
      name: 'Injector fused',
      recall: 1,
      mrr: 0.9,
      ndcg: 0.925,
      p50: 57,
      p95: 60
    },
    {
      id: 'docs2db',
      name: 'Docs2DB',
      recall: 0.95,
      mrr: 0.892,
      ndcg: 0.907,
      p50: null,
      p95: null
    }
  ]
}

export const media = {
  id: 'media',
  title: 'Media',
  caption:
    'lab-clip.mp4 is three H.264 frames. The injector samples one frame a second, at most eight, and embeds each frame. Docling reads the words on the frame. Whisper base.en on CPU attaches each phrase to the frame it was spoken over. There is no separate audio embedding and no caption model. Docs2DB is not run on the clip.',
  rows: [
    {
      question: 'On the frame: “Qdrant MaxSim frame”',
      hit: 'lab-clip.mp4 sample 2, all four injector lists'
    },
    {
      question: 'Spoken: “open the door”',
      hit: 'lab-clip.mp4 sample 2 on text, dense, and fused'
    }
  ],
  note: 'The spoken question is not a visual question. The visual list did not put sample 2 first for it.'
}

export const openRag = {
  id: 'open-rag',
  title: 'Open RAG Bench',
  status: 'Stage A ingest in progress',
  caption:
    'Open RAG Bench is running and has no table yet. A score stays off this page until the injector README has one.',
  facts: [
    'Dataset: vectara/open_ragbench — 1,000 arXiv papers and 3,045 questions.',
    'A label is a paper and a section, not a page. The published table will have two scores, paper and page, and will say how many questions the page score dropped.',
    'Columns stay visual, text, dense, and fused, plus Docs2DB. Rows split by how the question was written: text, figure, table, or both.',
    'Devices stay named: injector Granite on the GPU, Docs2DB Granite on CPU.',
    'Stage A is 40 golden papers and 40 hard negatives. Stage B is the full 1,000 papers. The page will say which stage the table is.'
  ]
}

export const nextWork = {
  id: 'next',
  title: '0.0.4',
  caption:
    'A folder you drop media into, searchable while ingest is still going, and a search tool a client loads beside the MCP server for RHEL. It is not running. This page can mention it as next work. It cannot show a result for it.'
}

export const faq = [
  {
    question: 'Does this page say one system retrieves better?',
    answer:
      'No. The three checks stay apart. Wiring shows the pipes connect. Corpus v1 is a synthetic set where a wrong page is possible. Media is injector-only. None of them is a general retrieval ranking.'
  },
  {
    question: 'Where do the numbers come from?',
    answer:
      'They are copied from the public README and docs/RESULTS.md in dasmlab/colpali-go-injector. This page does not invent a score.'
  },
  {
    question: 'When will Open RAG Bench appear?',
    answer:
      'When the injector README prints that table. Until then this page shows that the run is in progress and lists the dataset facts only.'
  }
]
