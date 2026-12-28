<script setup>
import { nextTick, ref } from 'vue'

const props = defineProps({
  busy: Boolean,
  message: String,
  login: { type: Function, required: true },
})
const password = ref('')
const passwordInput = ref(null)

async function signIn() {
  await props.login(password.value)
  await nextTick()
  passwordInput.value?.focus()
  passwordInput.value?.select()
}
</script>

<template>
  <main class="login">
    <form class="login-form" @submit.prevent="signIn">
      <span class="brand-mark" aria-hidden="true"></span>
      <h1 id="page-heading" tabindex="-1">Masuk ke Lembar</h1>
      <div class="field">
        <label for="password">Kata sandi</label>
        <input id="password" ref="passwordInput" v-model="password" type="password" autocomplete="current-password" required
          :disabled="busy" :aria-invalid="!!message" :aria-describedby="message ? 'login-error' : undefined">
        <p v-if="message" id="login-error" class="field-error" role="alert">{{ message }}</p>
      </div>
      <button class="primary" :disabled="busy">{{ busy ? 'Sedang masuk…' : 'Masuk' }}</button>
    </form>
    <div class="login-art" aria-hidden="true"><span class="raster" data-pattern="1"></span></div>
  </main>
</template>
