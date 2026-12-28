<script setup>
// Articles without a cover get one of three halftone patterns, fixed by their ID.
defineProps({ src: String, seed: { type: Number, default: 1 } })
</script>

<template>
  <span class="cover-art">
    <img v-if="src" :src="src" loading="lazy" alt="">
    <span v-else class="raster" :data-pattern="seed % 3 + 1"></span>
  </span>
</template>
