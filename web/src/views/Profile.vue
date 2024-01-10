<template>
  <div class="app-shell min-h-screen bg-theme-bg">
    <AppNav />

    <div class="w-full px-4 sm:px-6 lg:px-8 py-8">
      <main>
        <div class="mb-8">
          <h1 class="text-2xl font-semibold text-theme-text">{{ $t('profile.title') }}</h1>
          <p class="text-sm text-theme-textLight mt-1">{{ $t('profile.subtitle') }}</p>
        </div>

        <div v-if="errorMessage" class="mb-6 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
          {{ errorMessage }}
        </div>

        <section class="rounded-xl bg-white border border-theme-border shadow-sm overflow-hidden">
          <div class="px-6 py-4 border-b border-theme-border bg-primary-50/50">
            <h2 class="text-base font-semibold text-theme-text">{{ $t('profile.account') }}</h2>
            <p class="text-xs text-theme-textLight mt-0.5">{{ $t('profile.account_subtitle') }}</p>
          </div>
          <div class="p-6 space-y-6">
            <div class="flex flex-col sm:flex-row items-start sm:items-center gap-6">
              <div class="shrink-0">
                <img
                  :src="user?.avatar ?? ''"
                  :alt="user?.email ?? 'Avatar'"
                  class="h-20 w-20 rounded-full border-2 border-theme-border object-cover"
                >
              </div>
              <div class="min-w-0 flex-1 space-y-4">
                <div>
                  <label for="profile-name" class="block text-sm font-medium text-theme-text mb-1.5">{{ $t('profile.display_name') }}</label>
                  <input
                    id="profile-name"
                    v-model="form.name"
                    type="text"
                    class="input-field max-w-md"
                    :placeholder="$t('profile.display_name_placeholder')"
                    :disabled="loading"
                  >
                </div>
                <div>
                  <p class="block text-sm font-medium text-theme-text mb-1.5">{{ $t('profile.email') }}</p>
                  <p class="text-sm text-theme-text">{{ user?.email }}</p>
                </div>
              </div>
            </div>

            <div class="pt-4 border-t border-theme-border space-y-4">
              <h3 class="text-sm font-semibold text-theme-text">{{ $t('profile.preferences') }}</h3>
              <p class="text-xs text-theme-textLight">{{ $t('profile.preferences_subtitle') }}</p>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-5 max-w-2xl">
                <div>
                  <label for="profile-theme" class="block text-xs font-medium text-theme-textLight uppercase tracking-wider mb-2">{{ $t('nav.theme') }}</label>
                  <select
                    id="profile-theme"
                    v-model="form.theme"
                    class="input-field max-w-xs"
                    :disabled="loading"
                  >
                    <option value="default">{{ $t('nav.theme_default') }}</option>
                    <option value="classic">{{ $t('nav.theme_classic') }}</option>
                    <option value="blue">{{ $t('nav.theme_blue') }}</option>
                    <option value="slate">{{ $t('nav.theme_slate') }}</option>
                    <option value="emerald">{{ $t('nav.theme_emerald') }}</option>
                    <option value="dark">{{ $t('nav.theme_dark') }}</option>
                  </select>
                </div>
                <div>
                  <label for="profile-language" class="block text-xs font-medium text-theme-textLight uppercase tracking-wider mb-2">{{ $t('nav.language') }}</label>
                  <select
                    id="profile-language"
                    v-model="form.language"
                    class="input-field max-w-xs"
                    :disabled="loading"
                  >
                    <option value="en">{{ $t('nav.english') }}</option>
                    <option value="fr">{{ $t('nav.french') }}</option>
                  </select>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-5 pt-4 border-t border-theme-border">
              <div>
                <p class="text-xs font-medium text-theme-textLight uppercase tracking-wide mb-1">{{ $t('profile.role') }}</p>
                <p class="text-sm text-theme-text capitalize">{{ user?.role }}</p>
              </div>
              <div>
                <p class="text-xs font-medium text-theme-textLight uppercase tracking-wide mb-1">{{ $t('profile.last_login') }}</p>
                <p class="text-sm text-theme-text">{{ formatDate(user.lastLoginAt) }}</p>
              </div>
              <div>
                <p class="text-xs font-medium text-theme-textLight uppercase tracking-wide mb-1">{{ $t('profile.member_since') }}</p>
                <p class="text-sm text-theme-text">{{ formatDate(user.createdAt) }}</p>
              </div>
            </div>

            <div class="flex items-center justify-end pt-2">
              <button
                type="button"
                class="btn-primary"
                :disabled="loading"
                @click="handleSave"
              >
                <span v-if="!loading">{{ $t('profile.save_changes') }}</span>
                <span v-else class="inline-flex items-center gap-2">
                  <svg class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24" aria-hidden="true">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                  </svg>
                  {{ $t('profile.saving') }}
                </span>
              </button>
            </div>
          </div>
        </section>

      </main>
    </div>

  </div>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { auth_api } from '@/api'
import AppNav from '@/comp/AppNav.vue'
import { showFlash } from '@/lib/flash'
import { user, saveUser } from '@/lib/auth'
import { applyUserPreferences, USER_LANGUAGE_EN, USER_THEME_DEFAULT } from '@/lib/preferences'
import { errorText } from '@/lib/error'

const { t } = useI18n()
const loading = ref(false)
const errorMessage = ref(null)

const form = reactive({
  name: user.value?.name,
  language: user.value?.language ?? USER_LANGUAGE_EN,
  theme: user.value?.theme ?? USER_THEME_DEFAULT,
})

watch(user, (userData) => {
  if (userData) {
    form.name = userData.name
    form.language = userData.language ?? USER_LANGUAGE_EN
    form.theme = userData.theme ?? USER_THEME_DEFAULT
  }
}, { immediate: true, deep: true })

function formatDate(iso) {
  if (!iso) return '—'
  try {
    return new Date(iso).toLocaleDateString(undefined, { dateStyle: 'medium' })
  } catch {
    return iso
  }
}

async function handleSave() {
  loading.value = true
  errorMessage.value = null

  const payload = {
    name: form.name.trim(),
    language: form.language,
    theme: form.theme,
  }

  try {
    const res = await auth_api.updateProfile(payload)
    saveUser(res.data.user)
    applyUserPreferences(res.data.user)
    showFlash(t('common.saved'))
  } catch (err) {
    errorMessage.value = errorText(err, t('profile.update_failed'))
  } finally {
    loading.value = false
  }
}
</script>
