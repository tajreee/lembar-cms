<script setup>
import { ref } from 'vue'
import { imageSize, prepareImage } from './articleImage.js'
import CoverArt from './CoverArt.vue'

defineProps({ disabled: Boolean, error: String, seed: Number })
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
    feedback.value = 'Dikompres dari ' + imageSize(file.size) + ' menjadi ' + imageSize(image.bytes) + '.'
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
  <section class="field" aria-label="Sampul artikel">
    <strong class="label">Sampul</strong>
    <span v-if="cover" class="cover-art"><img :src="cover" alt="Pratinjau sampul"></span>
    <CoverArt v-else :seed="seed" />
    <div class="cover-actions">
      <button type="button" class="text-button" :disabled="disabled || processing" @click="picker.click()">{{ cover ? 'Ganti sampul' : 'Pilih sampul' }}</button>
      <button v-if="cover" type="button" class="text-button" :disabled="disabled || processing" @click="remove">Hapus sampul</button>
    </div>
    <p class="hint" aria-live="polite" :class="{ 'field-error': error || failed }">{{ error || feedback || 'Opsional. Gunakan JPG, PNG, atau WebP.' }}</p>
    <input ref="picker" class="image-picker" type="file" aria-label="Berkas sampul" accept="image/jpeg,image/png,image/webp" @change="select">
  </section>
</template>
