/**
 * Published ColPali injector scores.
 * Copy of dasmlab/colpali-go-injector README + docs/RESULTS.md.
 * Do not add a number that those files do not already print.
 */

export const COLPALI_REPO = 'https://github.com/dasmlab/colpali-go-injector'
export const COLPALI_RESULTS_MD = `${COLPALI_REPO}/blob/main/docs/RESULTS.md`
export const COLPALI_PLANS_MD = `${COLPALI_REPO}/blob/main/PLANS.md`
export const COLPALI_README = `${COLPALI_REPO}/blob/main/README.md`
export const COLPALI_SPEED_MD = `${COLPALI_REPO}/blob/main/docs/SPEED.md`
export const COLPALI_RELEASE_003 = `${COLPALI_REPO}/releases/tag/0.0.3`
export const COLPALI_RELEASE_003B = `${COLPALI_REPO}/releases/tag/0.0.3-b`
export const COLPALI_RELEASE_004 = `${COLPALI_REPO}/releases/tag/0.0.4`
export const COLPALI_RELEASE_004_MD = `${COLPALI_REPO}/blob/0.0.4/docs/RELEASE-0.0.4.md`
export const COLPALI_REVIEW_004_MD = `${COLPALI_REPO}/blob/0.0.4/docs/REVIEW-0.0.4.md`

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

export const RESULT_TABS = [
  { name: 'overview', label: 'Overview' },
  { name: 'live', label: 'Live folder (0.0.4)' },
  { name: 'wiring', label: 'Wiring' },
  { name: 'corpus', label: 'Corpus v1' },
  { name: 'media', label: 'Media' },
  { name: 'open-rag', label: 'Open RAG' },
  { name: 'next', label: 'Later' }
]

export const wiring = {
  id: 'wiring',
  title: 'Wiring check',
  chip: '0.0.1 fixture',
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
  chip: '0.0.2',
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
  chip: 'Injector only',
  caption:
    'lab-clip.mp4 is three H.264 frames. A file of eight seconds or less samples one frame a second, at most eight. A longer file samples one frame every ten seconds, at most 32 — the 0.0.4 budget, shown in the Live folder tab. The injector embeds each frame. Docling reads the words on the frame. Whisper base.en on CPU attaches each phrase to the frame it was spoken over. There is no separate audio embedding and no caption model. Docs2DB is not run on the clip.',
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

function triple(recall, mrr, ndcg) {
  return { recall, mrr, ndcg }
}

function openRagSource(source, questions, visual, text, dense, fused, docs2db) {
  return { source, questions, visual, text, dense, fused, docs2db }
}

function openRagChartRows(allSource) {
  return [
    { id: 'visual', name: 'Injector visual', ...allSource.visual },
    { id: 'text', name: 'Injector text', ...allSource.text },
    { id: 'dense', name: 'Injector dense', ...allSource.dense },
    { id: 'fused', name: 'Injector fused', ...allSource.fused },
    { id: 'docs2db', name: 'Docs2DB', ...allSource.docs2db }
  ]
}

const stageADocumentSources = [
  openRagSource('all', 302, triple(0.99, 0.985, 0.986), triple(0.255, 0.255, 0.255), triple(0.967, 0.929, 0.937), triple(1, 0.99, 0.993), triple(0.997, 0.997, 0.997)),
  openRagSource('text', 186, triple(0.984, 0.978, 0.98), triple(0.355, 0.355, 0.355), triple(0.968, 0.924, 0.934), triple(1, 0.987, 0.99), triple(0.995, 0.995, 0.995)),
  openRagSource('text-image', 75, triple(1, 0.991, 0.993), triple(0.067, 0.067, 0.067), triple(0.947, 0.903, 0.911), triple(1, 0.993, 0.995), triple(1, 1, 1)),
  openRagSource('text-table', 15, triple(1, 1, 1), triple(0.067, 0.067, 0.067), triple(1, 1, 1), triple(1, 1, 1), triple(1, 1, 1)),
  openRagSource('text-table-image', 26, triple(1, 1, 1), triple(0.192, 0.192, 0.192), triple(1, 1, 1), triple(1, 1, 1), triple(1, 1, 1))
]

const stageAPageSources = [
  openRagSource('all', 293, triple(0.772, 0.676, 0.668), triple(0.176, 0.181, 0.169), triple(0.725, 0.622, 0.614), triple(0.821, 0.734, 0.723), triple(0.83, 0.703, 0.716)),
  openRagSource('text', 177, triple(0.84, 0.718, 0.73), triple(0.262, 0.266, 0.251), triple(0.822, 0.67, 0.689), triple(0.906, 0.795, 0.806), triple(0.908, 0.768, 0.794)),
  openRagSource('text-image', 75, triple(0.663, 0.579, 0.554), triple(0.036, 0.033, 0.032), triple(0.584, 0.545, 0.502), triple(0.694, 0.615, 0.589), triple(0.716, 0.61, 0.606)),
  openRagSource('text-table', 15, triple(0.833, 0.742, 0.747), triple(0.067, 0.067, 0.067), triple(0.6, 0.526, 0.526), triple(0.9, 0.712, 0.746), triple(0.867, 0.583, 0.647)),
  openRagSource('text-table-image', 26, triple(0.582, 0.632, 0.523), triple(0.064, 0.096, 0.067), triple(0.544, 0.576, 0.476), triple(0.566, 0.678, 0.528), triple(0.603, 0.601, 0.539))
]

const fullDocumentSources = [
  openRagSource('all', 3045, triple(0.98, 0.949, 0.956), triple(0.285, 0.283, 0.284), triple(0.852, 0.761, 0.781), triple(0.987, 0.957, 0.964), triple(0.989, 0.966, 0.972)),
  openRagSource('text', 1914, triple(0.978, 0.946, 0.954), triple(0.366, 0.363, 0.363), triple(0.865, 0.776, 0.796), triple(0.99, 0.959, 0.966), triple(0.987, 0.968, 0.973)),
  openRagSource('text-image', 763, triple(0.98, 0.945, 0.953), triple(0.165, 0.163, 0.164), triple(0.813, 0.72, 0.74), triple(0.976, 0.95, 0.956), triple(0.995, 0.96, 0.969)),
  openRagSource('text-table', 148, triple(0.986, 0.984, 0.984), triple(0.101, 0.101, 0.101), triple(0.872, 0.8, 0.815), triple(0.993, 0.976, 0.98), triple(0.993, 0.983, 0.986)),
  openRagSource('text-table-image', 220, triple(0.986, 0.969, 0.973), triple(0.127, 0.127, 0.127), triple(0.859, 0.751, 0.776), triple(0.991, 0.958, 0.966), triple(0.982, 0.956, 0.963))
]

const fullPageSources = [
  openRagSource('all', 2870, triple(0.727, 0.638, 0.624), triple(0.202, 0.209, 0.198), triple(0.608, 0.528, 0.517), triple(0.776, 0.698, 0.681), triple(0.816, 0.719, 0.719)),
  openRagSource('text', 1780, triple(0.789, 0.683, 0.682), triple(0.29, 0.293, 0.282), triple(0.675, 0.576, 0.575), triple(0.849, 0.75, 0.749), triple(0.877, 0.784, 0.79)),
  openRagSource('text-image', 733, triple(0.608, 0.545, 0.513), triple(0.063, 0.076, 0.064), triple(0.499, 0.445, 0.416), triple(0.653, 0.61, 0.567), triple(0.722, 0.616, 0.607)),
  openRagSource('text-table', 141, triple(0.727, 0.632, 0.622), triple(0.059, 0.071, 0.061), triple(0.53, 0.477, 0.461), triple(0.741, 0.661, 0.645), triple(0.799, 0.647, 0.661)),
  openRagSource('text-table-image', 216, triple(0.618, 0.58, 0.525), triple(0.047, 0.058, 0.048), triple(0.475, 0.454, 0.411), triple(0.619, 0.595, 0.538), triple(0.638, 0.576, 0.544))
]

export const openRag = {
  id: 'open-rag',
  title: 'Open RAG Bench',
  stages: [
    {
      id: 'full',
      label: 'Full set (0.0.3-b)',
      chip: '0.0.3-b full set',
      status: 'Published 2026-12-24',
      releaseUrl: COLPALI_RELEASE_003B,
      caption:
        'vectara/open_ragbench full set: 400 golden papers, 600 hard negatives, 1,000 PDFs in the index, scored 2026-12-24. Three thousand forty-five questions cite the golden papers. A label is a paper and a section. Injector dense is Granite 30M on the GPU. Docs2DB is Granite 30M on CPU. Each stored list is the first 10 hits.',
      document: {
        caption:
          'A hit counts when the paper matches. Pages of one paper collapse to one hit at the highest score. All 3,045 questions are in this table. The 600 hard negatives are in the index.',
        sources: fullDocumentSources,
        chartRows: openRagChartRows(fullDocumentSources[0])
      },
      page: {
        caption:
          'A hit counts when the paper and the crosswalk page both match. One hundred seventy-five questions have no page: 134 text, 30 text-image, 7 text-table, and 4 text-table-image. They remain in the document table. This table has 2,870 questions.',
        sources: fullPageSources,
        chartRows: openRagChartRows(fullPageSources[0])
      },
      latency: {
        caption: 'Injector query latency on the 1,000-paper index.',
        rows: [
          { id: 'visual', name: 'Injector visual', p50: 5251, p95: 6812 },
          { id: 'text', name: 'Injector text', p50: 6210, p95: 6606 },
          { id: 'dense', name: 'Injector dense', p50: 306, p95: 351 },
          { id: 'fused', name: 'Injector fused', p50: 11747, p95: 13459 },
          { id: 'docs2db', name: 'Docs2DB', p50: null, p95: null }
        ],
        notes: [
          'The resumed Stage B sweep embedded 11,193 pages in 90,286 seconds, 0.124 pages per second. Skipped pages are not in that rate. Stage A landed at 0.1 to 0.3 pages per second.',
          'Twenty papers kept their visual pages and failed the text pass.',
          'The Docs2DB resume skipped the 1,000 conversions already stored, chunked them in 192 seconds, and embedded them on CPU in 17,440 seconds. The run from that resume through load took 17,731 seconds.'
        ]
      }
    },
    {
      id: 'stage-a',
      label: 'Stage A (0.0.3)',
      chip: '0.0.3 Stage A',
      status: 'Published 2026-12-17',
      releaseUrl: COLPALI_RELEASE_003,
      caption:
        'vectara/open_ragbench Stage A: 40 golden papers, 40 hard negatives, 80 PDFs in the index, scored 2026-12-17. Three hundred two questions cite the golden papers. A label is a paper and a section. Injector dense is Granite 30M on the GPU. Docs2DB is Granite 30M on CPU. The Stage A hit files are unchanged by the full-set run.',
      document: {
        caption:
          'A hit counts when the paper matches. Pages of one paper collapse to one hit at the highest score. All 302 questions are in this table. The 40 hard negatives are in the index.',
        sources: stageADocumentSources,
        chartRows: openRagChartRows(stageADocumentSources[0])
      },
      page: {
        caption:
          'A hit counts when the paper and the crosswalk page both match. Nine questions have no page. All nine are text. They remain in the document table. This table has 293 questions.',
        sources: stageAPageSources,
        chartRows: openRagChartRows(stageAPageSources[0])
      },
      latency: {
        caption: 'Injector query latency on the 80-paper index.',
        rows: [
          { id: 'visual', name: 'Injector visual', p50: 926, p95: 1157 },
          { id: 'text', name: 'Injector text', p50: 1107, p95: 1212 },
          { id: 'dense', name: 'Injector dense', p50: 52, p95: 62 },
          { id: 'fused', name: 'Injector fused', p50: 2092, p95: 2366 },
          { id: 'docs2db', name: 'Docs2DB', p50: null, p95: null }
        ],
        notes: [
          'The Docs2DB run that wrote the hit file took 6238 seconds from the resumed conversion through load.',
          'Embedding the 80 papers on CPU took 4086 seconds. Loading them took 26 seconds.'
        ]
      }
    }
  ]
}

export const live = {
  id: 'live',
  title: 'Live folder',
  chip: '0.0.4',
  status: 'Released 2026-12-27 · lab record 2026-12-26',
  caption:
    '0.0.4 is the live index. Drop a PDF, a still, or a video into a folder, and the injector indexes it without a manual ingest command. A question asked while that ingest is still running can already see a page or a frame that has landed. The model weights do not change. The published Open RAG tables from 0.0.3-B stay the measurement.',
  features: [
    {
      id: 'drop',
      title: 'Drop a file',
      body: 'Put a PDF, a still, or a video into $HOME/.local/share/colpali-injector/inbox, or open http://127.0.0.1:8000/ and drop it on the page. The page only writes the inbox and calls gateway search. It does not embed.'
    },
    {
      id: 'watch',
      title: 'Inbox watcher',
      body: 'watch.service is a user service. Create and update ingest with no manual command. Delete removes that document from Qdrant and Postgres. A finished file moves to inbox/done.'
    },
    {
      id: 'upsert',
      title: 'Search while it ingests',
      body: 'Each page hash is written as soon as the Qdrant upsert succeeds. After each video frame lands, Docling reads it and Granite embeds the words, before Whisper returns. A query during ingest reads whatever is already stored.'
    },
    {
      id: 'stores',
      title: 'Separate live stores',
      body: 'The watcher and search use Qdrant collection live and Postgres database colpali_live. The Open RAG collection pages and database colpali stay in place, so the published ranks do not move.'
    },
    {
      id: 'search',
      title: 'One search, four doors',
      body: 'search on the command line, POST /search on the gateway, the MCP tool search on colpali-mcp, and the question box on the drop page. Each hit is a document, a page, a timestamp for a video frame, the chunk text, a score, and a mode. The tool does not write a paragraph.'
    },
    {
      id: 'mcp',
      title: 'Beside the RHEL MCP server',
      body: 'A client such as Goose can load colpali-mcp next to the unmodified linux-mcp-server. colpali-mcp has one tool, search. linux-mcp-server is not patched.'
    }
  ],
  gooseSnippet: `extensions:
  linux-mcp-server:
    cmd: linux-mcp-server
  colpali-mcp:
    cmd: /home/dasm/colpali-injector/colpali-mcp`,
  frameBudget: {
    title: 'Video frame budget',
    caption:
      'Thirty-two frames is the GPU budget for one video on this card. A longer file is a coarser scan. Docs2DB is not run on the video.',
    rules: [
      { id: 'short', when: '8 seconds or less', rate: '1 frame a second', cap: 'at most 8 frames' },
      { id: 'long', when: 'Longer than 8 seconds', rate: '1 frame every 10 seconds', cap: 'at most 32 frames' }
    ]
  },
  gate: {
    title: 'Before, during, and after',
    caption:
      'One two-minute clip, live-clip.mp4, carries the words “amber relay token” drawn and spoken at 50 seconds. That moment is page 6, timestamp 50000 ms. The question was “Where is the amber relay token?”',
    target: 'live-clip.mp4#6',
    lists: ['visual', 'text', 'dense', 'fused'],
    rows: [
      {
        id: 'before',
        when: 'Before the watcher saw the file',
        visual: 'lab-notes.pdf#3',
        text: 'none',
        dense: 'gpu-quota.pdf#2',
        fused: 'gpu-quota.pdf#2'
      },
      {
        id: 'during',
        when: 'During, after page 6 landed, ingest still running',
        visual: 'live-clip.mp4#6',
        text: 'none',
        dense: 'gpu-quota.pdf#2',
        fused: 'gpu-quota.pdf#2'
      },
      {
        id: 'after',
        when: 'After ingest finished',
        visual: 'live-clip.mp4#6',
        text: 'live-clip.mp4#6',
        dense: 'live-clip.mp4#6',
        fused: 'live-clip.mp4#6'
      }
    ],
    notes: [
      'The during gate is rank 1 on dense or on visual. Visual already named the labeled frame while ingest was still running.',
      'Granite moved from a miss to a hit after the transcript was attached. Fused during still followed the dense miss.',
      'The watcher stored 12 frames, one every ten seconds. That ingest took 143.4 seconds. The first labeled frame landed 27 seconds after the drop.'
    ]
  },
  parity: {
    title: 'Same answer from every door',
    caption:
      'bench on the live lab-notes questions, then the same three questions through CLI search, gateway POST /search, and MCP tools/call search. Fused top hit for each.',
    columns: ['bench', 'CLI', 'Gateway', 'MCP'],
    rows: [
      { question: 'OpenShift GPU infrastructure', hit: 'lab-notes.pdf#1' },
      { question: 'Qdrant MaxSim visual retrieval', hit: 'lab-notes.pdf#2' },
      { question: 'PostgreSQL pgvector text chunks', hit: 'lab-notes.pdf#3' }
    ],
    note: 'Lab-notes on the live stores is still Recall@5 1.000, MRR 1.000, and nDCG@5 1.000 on visual, text, dense, and fused.'
  },
  latency: {
    caption:
      'Search latency on this small live index. The Open RAG fused p50 of about 12 seconds stays the published full-set number.',
    rows: [
      { id: 'visual', name: 'Live visual', p50: 58, p95: 89 },
      { id: 'text', name: 'Live text', p50: 1, p95: 4 },
      { id: 'dense', name: 'Live dense', p50: 9, p95: 43 },
      { id: 'fused', name: 'Live fused', p50: 68, p95: 136 }
    ]
  },
  checks: [
    'Dropping gpu-quota.pdf with no ingest command: 5 pages embedded, 6 chunks, 6.7 seconds. The file moved to inbox/done.',
    'Removing an ingested badge-slide.pdf from inbox/done took live points from 25 to 20.',
    'On the drop page, POST /drop with badge-slide.pdf finished in 16 seconds. POST /search for “Which rollout state is marked green?” returned badge-slide.pdf page 3.',
    'The Open RAG collection stayed at 26,401 points. The 0.0.3 and 0.0.3-b tags stay where they are.'
  ],
  learned: [
    'Search and ingest shared the one ColPali process. The during query waited its turn and still returned.',
    'Twelve frames at one every ten seconds were enough to find the labeled moment in a two-minute clip.',
    'A private :Z mount broke the shared inbox. :z lets the gateway and the watcher share it.',
    'Search latency on the live lab index is tens of milliseconds, not the Open RAG full-set seconds.'
  ]
}

export const nextWork = {
  id: 'next',
  title: 'Later',
  caption:
    'No release after 0.0.4 is planned yet. The later work named in PLANS.md is batching ColPali and then Granite, skipping OCR when a PDF already has a text layer, and retrying chunks without dropping pages already in Qdrant. A second ColPali process stays off this 6 GiB card. The cluster service and the Kubernetes manifests stay unapplied. This page shows no result for any of it.'
}

export const speedNote = {
  id: 'speed',
  title: 'Why ingest is slow',
  caption:
    'Querying is already quick. Ingest is the slow part. Stage A landed at 0.1 to 0.3 embedded pages per second. The 0.0.3-B sweep used ingest-dir, which overlaps Docling on one paper with ColPali on the next, and embedded 11,193 pages at 0.124 pages per second. The free half of the 6 GiB card does not make a single call faster. Batching and the text-layer path are not in the running ingest.',
  linkLabel: 'SPEED.md'
}

export const faq = [
  {
    question: 'Does this page say one system retrieves better?',
    answer:
      'No. The checks stay apart. Wiring shows the pipes connect. Corpus v1 is a synthetic set where a wrong page is possible. Media and the 0.0.4 live folder are injector-only. Open RAG Stage A and the full set are two published index sizes. None of them is a general retrieval ranking.'
  },
  {
    question: 'Where do the numbers come from?',
    answer:
      'They are copied from the public README and docs/RESULTS.md in dasmlab/colpali-go-injector, including the 0.0.3, 0.0.3-b, and 0.0.4 releases. This page does not invent a score.'
  },
  {
    question: 'What about the full 1,000-paper Open RAG set?',
    answer:
      'That is 0.0.3-b, published 2026-12-24: 1,000 papers and 3,045 questions. It is the default view in the Open RAG tab. Stage A stays one toggle away.'
  },
  {
    question: 'Did 0.0.4 change the published scores?',
    answer:
      'No. The model weights are unchanged and Open RAG was not rescored. The live folder writes to its own Qdrant collection and Postgres database. The live-clip rows are injector-only and stay out of the Docs2DB table.'
  },
  {
    question: 'Can I try the drop page from this site?',
    answer:
      'No. The drop page listens on 127.0.0.1:8000 on the lab VM. Inference stays on that machine, and a query does not call a hosted model. Run the repo to get your own.'
  }
]
