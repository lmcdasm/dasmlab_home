/**
 * Browser-side scale-down for mid-size camera videos.
 * Multi-GB / long .MOV clips are uploaded as-is — in-tab re-encode hangs the queue.
 */

export const VIDEO_SOFT_LIMIT_BYTES = 400 * 1024 * 1024 // stay under cluster/nginx 500MB fallback
/** Above this, skip MediaRecorder and PUT the original (server video ceiling is 5GiB). */
export const VIDEO_BROWSER_SCALE_MAX_BYTES = 900 * 1024 * 1024
/** Don't attempt in-browser encode for clips longer than this. */
export const VIDEO_BROWSER_SCALE_MAX_SEC = 6 * 60

function isVideoFile(file) {
  if (!file) return false
  if (typeof file.type === 'string' && file.type.startsWith('video/')) return true
  return /\.(mov|mp4|m4v|webm|avi|mkv)$/i.test(file.name || '')
}

function waitEvent(el, event, timeoutMs = 120000) {
  return new Promise((resolve, reject) => {
    const t = setTimeout(() => {
      cleanup()
      reject(new Error(`timeout waiting for ${event}`))
    }, timeoutMs)
    const onOk = () => {
      cleanup()
      resolve()
    }
    const onErr = () => {
      cleanup()
      reject(new Error(`media error during ${event}`))
    }
    const cleanup = () => {
      clearTimeout(t)
      el.removeEventListener(event, onOk)
      el.removeEventListener('error', onErr)
    }
    el.addEventListener(event, onOk, { once: true })
    el.addEventListener('error', onErr, { once: true })
  })
}

function pickMime() {
  const candidates = [
    'video/mp4;codecs=avc1.42E01E,mp4a.40.2',
    'video/mp4',
    'video/webm;codecs=vp9,opus',
    'video/webm;codecs=vp8,opus',
    'video/webm'
  ]
  if (typeof MediaRecorder === 'undefined' || !MediaRecorder.isTypeSupported) {
    return ''
  }
  return candidates.find((m) => MediaRecorder.isTypeSupported(m)) || ''
}

function outName(original, mime) {
  const base = String(original || 'clip').replace(/\.[^.]+$/, '')
  if (mime.startsWith('video/mp4')) return `${base}-scaled.mp4`
  return `${base}-scaled.webm`
}

function formatMB(bytes) {
  return `${(bytes / (1024 * 1024)).toFixed(0)}MB`
}

function withTimeout(promise, ms, label) {
  let timer
  return Promise.race([
    promise.finally(() => clearTimeout(timer)),
    new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error(label || `scale timed out after ${ms}ms`)), ms)
    })
  ])
}

/**
 * If the file is a mid-size oversized video, re-encode to a gallery-friendly size.
 * Giant camera originals skip encode and return unchanged for direct CDN upload.
 */
export async function maybeScaleVideo(file, { maxBytes = VIDEO_SOFT_LIMIT_BYTES, onProgress } = {}) {
  if (!isVideoFile(file) || file.size <= maxBytes) {
    return { file, scaled: false }
  }
  if (file.size > VIDEO_BROWSER_SCALE_MAX_BYTES) {
    return {
      file,
      scaled: false,
      skipped: 'too large for in-browser scale',
      note: `uploading original ${formatMB(file.size)} (skip browser scale)`
    }
  }
  if (typeof document === 'undefined' || typeof MediaRecorder === 'undefined') {
    return { file, scaled: false, skipped: 'no MediaRecorder' }
  }

  const mime = pickMime()
  if (!mime) {
    return { file, scaled: false, skipped: 'no supported recorder mime' }
  }

  const objectUrl = URL.createObjectURL(file)
  const video = document.createElement('video')
  video.muted = true
  video.playsInline = true
  video.preload = 'metadata'
  video.src = objectUrl

  try {
    return await withTimeout(
      scaleLoadedVideo(file, video, mime, onProgress),
      4 * 60 * 1000,
      'in-browser scale timed out — uploading original'
    )
  } catch (err) {
    return {
      file,
      scaled: false,
      skipped: err?.message || 'scale failed',
      note: `uploading original ${formatMB(file.size)}`
    }
  } finally {
    try {
      video.pause()
    } catch {
      /* ignore */
    }
    video.removeAttribute('src')
    video.load()
    URL.revokeObjectURL(objectUrl)
  }
}

async function scaleLoadedVideo(file, video, mime, onProgress) {
  await waitEvent(video, 'loadedmetadata', 45000)
  if (!video.videoWidth || !video.videoHeight || !Number.isFinite(video.duration) || video.duration <= 0) {
    return { file, scaled: false, skipped: 'unreadable video metadata' }
  }
  if (video.duration > VIDEO_BROWSER_SCALE_MAX_SEC) {
    return {
      file,
      scaled: false,
      skipped: 'clip too long for in-browser scale',
      note: `uploading original ${formatMB(file.size)} (${Math.round(video.duration / 60)}m)`
    }
  }

  const maxW = 1280
  const scale = Math.min(1, maxW / video.videoWidth)
  const width = Math.max(2, Math.round((video.videoWidth * scale) / 2) * 2)
  const height = Math.max(2, Math.round((video.videoHeight * scale) / 2) * 2)

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d', { alpha: false })
  if (!ctx) {
    return { file, scaled: false, skipped: 'no canvas' }
  }

  let srcStream
  try {
    srcStream = video.captureStream ? video.captureStream() : video.mozCaptureStream?.()
  } catch {
    srcStream = null
  }
  const canvasStream = canvas.captureStream(24)
  if (srcStream) {
    for (const track of srcStream.getAudioTracks()) {
      canvasStream.addTrack(track)
    }
  }

  const chunks = []
  const recorder = new MediaRecorder(canvasStream, {
    mimeType: mime,
    videoBitsPerSecond: 2_500_000,
    audioBitsPerSecond: 128_000
  })
  recorder.ondataavailable = (ev) => {
    if (ev.data && ev.data.size) chunks.push(ev.data)
  }

  const recorded = new Promise((resolve, reject) => {
    recorder.onerror = () => reject(new Error('MediaRecorder failed'))
    recorder.onstop = () => resolve()
  })

  video.currentTime = 0
  await waitEvent(video, 'seeked', 20000).catch(() => {})

  let raf = 0
  const paint = () => {
    if (!video.paused && !video.ended) {
      ctx.drawImage(video, 0, 0, width, height)
      if (typeof onProgress === 'function' && video.duration > 0) {
        onProgress(Math.min(99, Math.round((video.currentTime / video.duration) * 100)))
      }
      raf = requestAnimationFrame(paint)
    }
  }

  recorder.start(1000)
  raf = requestAnimationFrame(paint)
  await video.play()
  await waitEvent(video, 'ended', Math.ceil(video.duration + 30) * 1000)
  cancelAnimationFrame(raf)
  ctx.drawImage(video, 0, 0, width, height)

  if (recorder.state !== 'inactive') {
    recorder.stop()
  }
  await recorded

  for (const track of canvasStream.getTracks()) track.stop()
  if (srcStream) {
    for (const track of srcStream.getTracks()) track.stop()
  }

  const blob = new Blob(chunks, { type: mime.split(';')[0] })
  if (!blob.size || blob.size >= file.size) {
    return { file, scaled: false, skipped: 'scaled output not smaller' }
  }

  const scaledFile = new File([blob], outName(file.name, mime), {
    type: blob.type || mime.split(';')[0],
    lastModified: Date.now()
  })
  if (typeof onProgress === 'function') onProgress(100)
  return {
    file: scaledFile,
    scaled: true,
    fromBytes: file.size,
    toBytes: scaledFile.size,
    note: `scaled ${formatMB(file.size)} → ${formatMB(scaledFile.size)}`
  }
}
