<script setup>
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import mermaidURL from '@mermaid-js/tiny/dist/mermaid.tiny.js?url&no-inline'
import runnerURL from './diagram-runner.js?url&no-inline'
import { previewMarkdown } from './markdown.js'

const props = defineProps({ body: { type: String, required: true } })
const content = ref(null)
const output = computed(() => previewMarkdown(props.body))
let stop

onMounted(() => {
  stop = watch(output, ({ diagrams }, _, cleanup) => {
    if (!diagrams.length) return
    // Editing a line quickly should only render the final version.
    let frame
    function receive(event) {
      if (!frame || event.source !== frame.contentWindow) return
      const { ready, finished, slot, svg } = event.data || {}
      if (ready) frame.contentWindow.postMessage({ diagrams }, '*')
      if (finished) frame.remove()
      if (!Number.isInteger(slot) || typeof svg !== 'string') return
      const target = content.value?.querySelector(`[data-diagram="${slot}"]`)
      if (!target) return
      const img = new Image()
      img.alt = diagrams[slot].trimStart().startsWith('erDiagram') ? 'Diagram relasi entitas' : 'Diagram alur'
      img.onload = () => target.replaceChildren(img)
      img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg)
    }
    const timer = setTimeout(() => {
      frame = document.createElement('iframe')
      frame.className = 'render-frame'
      frame.setAttribute('sandbox', 'allow-scripts')
      frame.setAttribute('aria-hidden', 'true')
      frame.tabIndex = -1
      const nonce = crypto.getRandomValues(new Uint32Array(4)).join('-')
      const urls = [mermaidURL, runnerURL].map(url => new URL(url, location.href).href)
      const scripts = urls.map(url => `<script nonce="${nonce}" src="${url}"><\/script>`).join('')
      frame.srcdoc = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'nonce-${nonce}'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'"><body>${scripts}</body>`
      window.addEventListener('message', receive)
      document.body.append(frame)
    }, 200)
    cleanup(() => {
      clearTimeout(timer)
      window.removeEventListener('message', receive)
      frame?.remove()
    })
  }, { immediate: true, flush: 'post' })
})
onBeforeUnmount(() => stop?.())
</script>

<template>
  <div v-if="body.trim()" ref="content" class="markdown" v-html="output.html"></div>
  <p v-else class="preview-empty">Pratinjau akan tampil saat Anda menulis.</p>
</template>
