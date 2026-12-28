<script setup>
import Brand from './Brand.vue'

defineProps({ screen: { type: String, required: true }, busy: Boolean })
const emit = defineEmits(['dashboard', 'list', 'assistants', 'logout'])
</script>

<template>
  <header class="topbar">
    <Brand />
    <nav aria-label="Navigasi utama">
      <button :aria-current="screen === 'dashboard' ? 'page' : undefined" :disabled="busy" @click="emit('dashboard')">Dashboard</button>
      <button :aria-current="screen === 'list' ? 'page' : screen === 'editor' ? 'location' : undefined" :disabled="busy" @click="emit('list')">Artikel</button>
      <button :aria-current="screen === 'assistants' ? 'page' : undefined" :disabled="busy" @click="emit('assistants')">Akses AI</button>
    </nav>
    <button class="exit" :disabled="busy" @click="emit('logout')">Keluar</button>
  </header>
</template>
