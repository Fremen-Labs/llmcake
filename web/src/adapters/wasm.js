// Lazy loader for Go's llmcake.wasm praise matcher & anti-gaming engine.
let wasmPromise = null

function assetUrl(relPath) {
  const base = (import.meta.env && import.meta.env.BASE_URL) ? import.meta.env.BASE_URL : '/app/'
  const norm = base.endsWith('/') ? base : base + '/'
  return norm + relPath.replace(/^\/+/, '')
}

function loadScript(src) {
  return new Promise((resolve, reject) => {
    if (typeof globalThis.Go === 'function') {
      resolve()
      return
    }
    const existing = globalThis.document.querySelector('script[data-llmcake-wasm-exec="1"]')
    if (existing) {
      existing.addEventListener('load', () => resolve(), { once: true })
      existing.addEventListener('error', () => reject(new Error('Failed to load wasm_exec.js')), { once: true })
      return
    }
    const script = globalThis.document.createElement('script')
    script.src = src
    script.async = true
    script.dataset.llmcakeWasmExec = '1'
    script.onload = () => resolve()
    script.onerror = () => reject(new Error('Failed to load ' + src))
    globalThis.document.head.appendChild(script)
  })
}

async function instantiateWasm(url, importObject) {
  const response = await globalThis.fetch(url)
  if (!response.ok) {
    throw new Error('WASM fetch failed: HTTP ' + response.status)
  }
  if (typeof globalThis.WebAssembly.instantiateStreaming === 'function') {
    const contentType = response.headers.get('content-type') || ''
    if (contentType.includes('application/wasm')) {
      try {
        const res = await globalThis.WebAssembly.instantiateStreaming(response.clone(), importObject)
        return res.instance
      } catch {
        // Fall through to ArrayBuffer instantiation.
      }
    }
  }
  const bytes = await response.arrayBuffer()
  const res = await globalThis.WebAssembly.instantiate(bytes, importObject)
  return res.instance
}

async function waitForBridge(timeoutMs = 5000) {
  const start = Date.now()
  while (!globalThis.__llmcakeWasm) {
    if (Date.now() - start > timeoutMs) {
      throw new Error('WASM runtime initialized without __llmcakeWasm bridge')
    }
    await new Promise((r) => globalThis.setTimeout(r, 15))
  }
  return globalThis.__llmcakeWasm
}

export function loadWasm() {
  if (wasmPromise) return wasmPromise
  wasmPromise = (async () => {
    await loadScript(assetUrl('wasm/wasm_exec.js'))
    if (typeof globalThis.Go !== 'function') {
      throw new Error('Go WASM runtime unavailable after loading wasm_exec.js')
    }
    const go = new globalThis.Go()
    const instance = await instantiateWasm(assetUrl('wasm/llmcake.wasm'), go.importObject)
    // Intentionally not awaited: Go main() blocks on select{} to keep exports alive.
    go.run(instance).catch((err) => {
      if (globalThis.console) globalThis.console.error('llmcake wasm exited:', err)
    })
    return waitForBridge()
  })().catch((err) => {
    wasmPromise = null
    throw err
  })
  return wasmPromise
}

export async function evaluatePraise({
  text = '',
  botId = '',
  botName = '',
  history = [],
  nowMs = Date.now(),
  installId = '',
}) {
  const bridge = await loadWasm()
  const historyJson = JSON.stringify(
    (Array.isArray(history) ? history : []).map((c) => ({
      seq: Number(c.seq) || 0,
      created_unix_ms: Number(c.created_unix_ms) || 0,
      feedback: String(c.feedback || ''),
      bot_id: String(c.bot_id || ''),
      bot_name: String(c.bot_name || ''),
    })),
  )
  const raw = bridge.evaluate(
    String(text || ''),
    String(botId || ''),
    String(botName || ''),
    historyJson,
    Number(nowMs) || Date.now(),
    String(installId || ''),
  )
  return JSON.parse(raw)
}

let cachedCatalog = null

export async function getWasmCatalog() {
  if (cachedCatalog) return cachedCatalog
  const bridge = await loadWasm()
  const raw = bridge.catalog()
  cachedCatalog = JSON.parse(raw)
  return cachedCatalog
}

export async function mergeSyncReceipts(existing = [], incoming = []) {
  const bridge = await loadWasm()
  const raw = bridge.mergeSync(JSON.stringify(existing || []), JSON.stringify(incoming || []))
  return JSON.parse(raw)
}

export async function decodeSyncBundle(code = '') {
  const bridge = await loadWasm()
  const raw = bridge.decodeBundle(String(code || ''))
  return JSON.parse(raw)
}

export async function encodeSyncBundle(bundle, compressed = false) {
  const bridge = await loadWasm()
  const raw = bridge.encodeBundle(JSON.stringify(bundle || {}), Boolean(compressed))
  return JSON.parse(raw)
}
