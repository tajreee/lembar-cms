<script setup>
import { nextTick, ref } from 'vue'
import Brand from '../Brand.vue'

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
    <aside class="identity" aria-label="Lembar">
      <Brand />
      <img class="identity-mark" src="/lembar.svg" alt="">
      <div class="identity-foot">Panel pribadi</div>
    </aside>
    <section class="login-side">
      <form class="login-form" @submit.prevent="signIn">
        <h1 id="page-heading" tabindex="-1">Masuk ke panel</h1>
        <p>Gunakan sandi pemilik untuk melanjutkan.</p>
        <label for="password">Kata sandi</label>
        <input id="password" ref="passwordInput" v-model="password" type="password" autocomplete="current-password" required
          placeholder="Masukkan kata sandi" :disabled="busy" :aria-describedby="message ? 'login-error' : undefined">
        <p v-if="message" id="login-error" class="field-error" role="alert">{{ message }}</p>
        <button class="primary" :disabled="busy">{{ busy ? 'Sedang masuk…' : 'Masuk' }}</button>
      </form>
    </section>
  </main>
</template>
