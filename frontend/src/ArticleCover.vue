<script setup>
import { ref } from 'vue'
import { imageSize, prepareImage } from './articleImage.js'

defineProps({ disabled: Boolean, error: String })
const cover = defineModel({ type: String, default: '' })
const emit = defineEmits(['processing', 'edit'])
const picker = ref(null)
const processing = ref(false)
const feedback = ref('')
const failed = ref(false)

async function select(event) {
  const file = event.target.files[0]
  if (!file) return
  processing.value = true
  emit('processing', true)
  failed.value = false
  feedback.value = 'Memproses sampul…'
  try {
    const image = await prepareImage(file)
    cover.value = image.url
    emit('edit')
    feedback.value = imageSize(file.size) + ' → ' + imageSize(image.bytes)
  } catch (error) {
    failed.value = true
    feedback.value = error.message
  } finally {
    picker.value.value = ''
    processing.value = false
    emit('processing', false)
  }
}

function remove() {
  cover.value = ''
  feedback.value = ''
  failed.value = false
  emit('edit')
}
</script>

<template>
  <section class="cover-field" aria-label="Sampul artikel">
    <div class="cover-thumb">
      <img v-if="cover" :src="cover" alt="Pratinjau sampul">
      <svg v-else width="26" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true"><rect x="2.5" y="4" width="19" height="16" rx="2"/><circle cx="8" cy="9" r="1.5"/><path d="m3 17 5-5 4 4 4-6 5 7"/></svg>
    </div>
    <div class="cover-details"><strong>Sampul artikel</strong>
      <p aria-live="polite" :class="{ 'field-error': error || failed }">{{ error || feedback || 'Opsional · JPG, PNG, atau WebP' }}</p>
    </div>
    <div class="cover-actions">
      <button type="button" :disabled="disabled || processing" @click="picker.click()">{{ cover ? 'Ganti sampul' : 'Pilih sampul' }}</button>
      <button v-if="cover" type="button" :disabled="disabled || processing" @click="remove">Hapus sampul</button>
    </div>
    <input ref="picker" class="image-picker" type="file" aria-label="Berkas sampul" accept="image/jpeg,image/png,image/webp" @change="select">
  </section>
</template>
