<script setup>
import Brand from './Brand.vue'

defineProps({ screen: { type: String, required: true }, busy: Boolean })
const emit = defineEmits(['dashboard', 'list', 'logout'])
</script>

<template>
  <aside class="panel-rail">
    <Brand />
    <nav aria-label="Navigasi utama">
      <button :aria-current="screen === 'dashboard' ? 'page' : undefined" :disabled="busy" @click="emit('dashboard')">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 3h7v10H3z M14 3h7v6h-7z M3 17h7v4H3z M14 13h7v8h-7z"/></svg>
        Dashboard
      </button>
      <button :aria-current="screen === 'list' ? 'page' : screen === 'editor' ? 'location' : undefined" :disabled="busy" @click="emit('list')">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 3h11l3 3v15H5z M8 10h8 M8 14h8 M8 18h5"/></svg>
        Artikel
      </button>
    </nav>
    <button class="rail-exit" aria-label="Keluar" title="Keluar" :disabled="busy" @click="emit('logout')">
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M10 4H4v16h6 M9 12h12 M16 7l5 5-5 5"/></svg>
      <span>Keluar</span>
    </button>
  </aside>
</template>
