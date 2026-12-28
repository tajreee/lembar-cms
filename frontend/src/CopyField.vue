<script setup>
import { onBeforeUnmount, ref } from 'vue'
import { PhCheck, PhCopy } from '@phosphor-icons/vue'

const props = defineProps({ label: { type: String, required: true }, value: { type: String, required: true } })
const status = ref('')
const copied = ref(false)
let timer

async function copy() {
  clearTimeout(timer)
  status.value = ''
  try {
    await navigator.clipboard.writeText(props.value)
    copied.value = true
  } catch {
    copied.value = false
  }
  status.value = copied.value ? 'Tersalin' : 'Gagal menyalin. Pilih teksnya secara manual.'
  timer = setTimeout(() => { status.value = ''; copied.value = false }, 4000)
}
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="field">
    <span class="label">{{ label }}</span>
    <div class="copy-row">
      <code translate="no">{{ value }}</code>
      <button type="button" class="secondary" :aria-label="'Salin ' + label.toLowerCase()" @click="copy">
        <component :is="copied ? PhCheck : PhCopy" :size="20" aria-hidden="true" />
      </button>
      <span class="copy-status" role="status">{{ status }}</span>
    </div>
  </div>
</template>
