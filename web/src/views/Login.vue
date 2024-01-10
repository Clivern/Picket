<template>
  <div class="min-h-screen flex items-center justify-center bg-theme-bg px-4">
    <div class="max-w-sm w-full">
      <div class="text-center mb-10">
        <router-link to="/" class="inline-flex justify-center text-theme-text">
          <AppLogo :alt="$t('common.logo_alt')" class="h-28 w-auto" />
        </router-link>
      </div>

      <div class="text-center mb-8">
        <h1 class="text-2xl font-semibold text-theme-text tracking-tight">
          {{ $t('login.title') }}
        </h1>
        <p class="mt-2 text-sm text-theme-textLight leading-relaxed">
          {{ $t('login.subtitle') }}
        </p>
      </div>

      <div class="bg-white rounded-lg border border-theme-border p-8 shadow-sm">
        <form class="space-y-5" @submit.prevent="handleLogin">
          <div>
            <label for="login-email" class="block text-sm font-medium text-theme-text mb-2">
              {{ $t('login.email') }}
            </label>
            <input
              id="login-email"
              v-model="form.email"
              type="email"
              required
              autocomplete="username"
              class="input-field"
              :placeholder="$t('login.email_placeholder')"
              :disabled="loading"
            />
          </div>

          <div>
            <label for="login-password" class="block text-sm font-medium text-theme-text mb-2">
              {{ $t('login.password') }}
            </label>
            <input
              id="login-password"
              v-model="form.password"
              type="password"
              required
              autocomplete="current-password"
              class="input-field"
              :disabled="loading"
            />
          </div>

          <div v-if="error" class="rounded-md border border-red-200 bg-red-50 p-3">
            <p class="text-sm text-red-800 text-center">
              {{ error }}
            </p>
          </div>

          <div>
            <button
              type="submit"
              class="w-full btn-primary py-2.5 disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="loading"
            >
              {{ loading ? $t('login.submitting') : $t('login.submit') }}
            </button>
          </div>
        </form>
      </div>

      <p class="text-center text-xs text-theme-textLight mt-10">
        {{ $t('common.copyright') }}
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { auth_api, setup_api } from '@/api'
import { saveUser } from '@/lib/auth'
import { applyUserPreferences } from '@/lib/preferences'
import AppLogo from '@/comp/AppLogo.vue'
import { errorText } from '@/lib/error'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()

const form = reactive({
  email: '',
  password: '',
})

const loading = ref(false)
const error = ref(null)

function getRedirectTarget() {
  const redirect = route.query.redirect
  if (typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')) {
    return redirect
  }
  return '/select-workspace'
}

const handleLogin = async () => {
  loading.value = true
  error.value = null

  try {
    await auth_api.login({
      email: form.email,
      password: form.password,
    })

    const response = await auth_api.getProfile()
    saveUser(response.data?.user)
    applyUserPreferences(response.data?.user)
    router.replace(getRedirectTarget())
  } catch (err) {
    error.value = errorText(err, t('login.failed'))
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    const response = await setup_api.checkInstalled()
    if (!response.data.installed) {
      router.push('/setup')
    }
  } catch (err) {
    console.error('Failed to check setup status:', err)
  }
})
</script>
