<script setup>
import { ref } from 'vue'
import { PhCode, PhFlowArrow, PhImage, PhLinkSimple, PhListBullets, PhListNumbers, PhQuotes, PhTextB, PhTextHThree, PhTextHTwo, PhTextItalic } from '@phosphor-icons/vue'

defineProps({ disabled: Boolean, marks: { type: Object, required: true } })
const emit = defineEmits(['run'])

const groups = [
  { label: 'Struktur', tools: [['h2', 'Judul bagian', PhTextHTwo], ['h3', 'Subjudul', PhTextHThree]] },
  { label: 'Gaya teks', tools: [['bold', 'Tebal', PhTextB, 'Ctrl+B'], ['italic', 'Miring', PhTextItalic, 'Ctrl+I'], ['link', 'Tautan', PhLinkSimple, 'Ctrl+K']] },
  { label: 'Blok', tools: [['list', 'Daftar', PhListBullets], ['numbers', 'Daftar bernomor', PhListNumbers], ['quote', 'Kutipan', PhQuotes]] },
  { label: 'Sisipan', tools: [['code', 'Kode', PhCode], ['diagram', 'Diagram', PhFlowArrow], ['image', 'Gambar', PhImage]] },
]
const actions = ['link', 'diagram', 'image']
const names = groups.flatMap(group => group.tools.map(tool => tool[0]))
const current = ref(names[0])
const bar = ref(null)

// One tab stop for the toolbar; arrow keys move between its buttons.
function move(event) {
  const index = names.indexOf(current.value)
  const next = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: names.length - 1 }[event.key]
  if (next === undefined) return
  event.preventDefault()
  current.value = names.at(next % names.length)
  bar.value.querySelector(`[data-tool="${current.value}"]`).focus()
}
</script>

<template>
  <div ref="bar" class="toolbar" role="toolbar" aria-label="Format tulisan" aria-controls="body" @keydown="move">
    <div v-for="group in groups" :key="group.label" role="group" :aria-label="group.label">
      <button v-for="[name, label, icon, shortcut] in group.tools" :key="name" type="button" :data-tool="name" :disabled="disabled"
        :tabindex="current === name ? 0 : -1" :aria-label="label" :title="shortcut ? `${label} (${shortcut})` : label"
        :aria-pressed="actions.includes(name) ? undefined : !!marks[name]" @focus="current = name" @mousedown.prevent @click="emit('run', name)">
        <component :is="icon" :size="20" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
