<script setup>
import { computed, nextTick, ref } from 'vue'
import CopyField from '../CopyField.vue'
import { formatDate } from '../editor.js'

const props = defineProps({
  tokens: { type: Array, required: true },
  created: Object,
  busy: Boolean,
  message: String,
  add: { type: Function, required: true },
})
const emit = defineEmits(['remove'])
const name = ref('')
const nameInput = ref(null)
const createdHeading = ref(null)
const dialog = ref(null)
const selected = ref(null)

const server = location.origin + '/mcp'
const header = computed(() => 'Bearer ' + props.created?.token)
const command = computed(() => `claude mcp add --transport http --scope user lembar ${server} --header "Authorization: ${header.value}"`)

async function submit() {
  await props.add(name.value)
  await nextTick()
  if (props.message) return nameInput.value?.focus()
  name.value = ''
  createdHeading.value?.focus()
}
function askRemove(token) {
  selected.value = token
  dialog.value.returnValue = ''
  dialog.value.showModal()
}
function confirmRemove() {
  if (dialog.value.returnValue === 'remove') emit('remove', selected.value.id)
}
</script>

<template>
  <main class="page">
    <h1 id="page-heading" tabindex="-1">Akses AI</h1>
    <p class="lead">AI yang memegang token dapat membaca semua artikel dan menulis draf. Hanya Anda yang dapat menerbitkan dan menghapus artikel.</p>
    <form class="token-form" @submit.prevent="submit">
      <div class="field">
        <label for="token-name">Nama token</label>
        <input id="token-name" ref="nameInput" v-model="name" name="token-name" maxlength="60" autocomplete="off" required placeholder="Claude Duet"
          :disabled="busy" :aria-invalid="!!message" :aria-describedby="message ? 'token-error' : undefined">
      </div>
      <button class="primary" :disabled="busy">Buat token</button>
    </form>
    <p v-if="message" id="token-error" class="field-error" role="alert">{{ message }}</p>

    <section v-if="created" class="token-new" aria-labelledby="created-heading">
      <div>
        <h2 id="created-heading" ref="createdHeading" tabindex="-1">Hubungkan {{ created.name }}</h2>
        <p class="lead">Salin nilai header sekarang. Token tidak ditampilkan lagi setelah Anda meninggalkan halaman ini.</p>
      </div>
      <CopyField label="Alamat server" :value="server" />
      <CopyField label="Nilai header Authorization" :value="header" />
      <h3 class="steps-title">Di Claude</h3>
      <ol class="steps">
        <li>Buka <a href="https://claude.ai/customize/connectors" target="_blank" rel="noopener noreferrer">pengaturan konektor Claude</a>, lalu pilih <b>Add</b> dan <b>Add custom connector</b>.</li>
        <li>Tempel alamat server, lalu pilih <b>Continue</b>.</li>
        <li>Buka <b>Request headers</b>, pilih <b>authorization</b>, lalu tempel nilai header beserta kata Bearer.</li>
        <li>Pilih <b>Add</b>.</li>
      </ol>
      <CopyField label="Perintah untuk Claude Code" :value="command" />
    </section>

    <section v-if="tokens.length" aria-labelledby="tokens-heading">
      <div class="recent-head"><h2 id="tokens-heading">Token aktif</h2></div>
      <ul class="token-list">
        <li v-for="token in tokens" :key="token.id">
          <div>
            <strong>{{ token.name }}</strong>
            <span class="meta">Dibuat {{ formatDate(token.created_at) }}. {{ token.last_used_at ? 'Terakhir dipakai ' + formatDate(token.last_used_at) + '.' : 'Belum dipakai.' }}</span>
          </div>
          <button class="text-button danger" :disabled="busy" :aria-label="'Cabut ' + token.name" @click="askRemove(token)">Cabut</button>
        </li>
      </ul>
    </section>

    <Teleport to="body">
      <dialog ref="dialog" class="dialog" aria-labelledby="remove-title" aria-describedby="remove-text" @close="confirmRemove">
        <form method="dialog">
          <h2 id="remove-title">Cabut token ini?</h2>
          <p id="remove-text">AI yang memakai “{{ selected?.name }}” langsung kehilangan akses. Draf dan artikelnya tetap tersimpan.</p>
          <div class="dialog-actions">
            <button class="danger-action" value="remove">Cabut token</button>
            <button class="secondary" value="cancel" autofocus>Batal</button>
          </div>
        </form>
      </dialog>
    </Teleport>
  </main>
</template>
