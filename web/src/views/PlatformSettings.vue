<template>
  <div class="app-shell min-h-screen bg-theme-bg">
    <AppNav />

    <main class="w-full space-y-8 px-4 py-8 sm:px-6 lg:px-8">
      <div>
        <h1 class="text-3xl font-semibold text-theme-text">{{ $t('settings_page.title') }}</h1>
        <p class="mt-2 text-theme-textLight">{{ $t('settings_page.subtitle') }}</p>
      </div>

      <div
        v-if="errorMessage"
        class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
      >
        {{ errorMessage }}
      </div>

      <div
        v-if="loading"
        class="rounded-xl border border-theme-border bg-white p-8 text-center text-sm text-theme-textLight shadow-sm"
      >
        {{ $t('settings_page.loading') }}
      </div>

      <form v-else class="space-y-8" @submit.prevent="handleSave">
        <section class="overflow-hidden rounded-xl border border-theme-border bg-white shadow-sm">
          <div class="border-b border-theme-border px-6 py-4">
            <h2 class="text-lg font-semibold text-theme-text">{{ $t('settings_page.general') }}</h2>
            <p class="mt-1 text-sm text-theme-textLight">{{ $t('settings_page.general_desc') }}</p>
          </div>

          <div class="space-y-6 p-6">
            <div>
              <label for="platform-name" class="form-label">{{ $t('settings_page.platform_name') }}</label>
              <input
                id="platform-name"
                v-model="form.platformName"
                type="text"
                required
                maxlength="100"
                class="input-field"
                :disabled="saving"
              >
            </div>

            <div>
              <label for="platform-email" class="form-label">{{ $t('settings_page.platform_email') }}</label>
              <input
                id="platform-email"
                v-model="form.platformEmail"
                type="email"
                required
                maxlength="255"
                class="input-field"
                :disabled="saving"
              >
            </div>

            <div>
              <label for="platform-description" class="form-label">{{ $t('settings_page.platform_description') }}</label>
              <textarea
                id="platform-description"
                v-model="form.platformDescription"
                rows="3"
                maxlength="1024"
                class="input-field"
                :disabled="saving"
              />
            </div>
          </div>
        </section>

        <section class="overflow-hidden rounded-xl border border-theme-border bg-white shadow-sm">
          <div class="border-b border-theme-border px-6 py-4">
            <h2 class="text-lg font-semibold text-theme-text">{{ $t('settings_page.maintenance') }}</h2>
            <p class="mt-1 text-sm text-theme-textLight">{{ $t('settings_page.maintenance_desc') }}</p>
          </div>

          <div class="p-6">
            <label class="flex w-full cursor-pointer items-center justify-between gap-6">
              <span>
                <span class="block text-sm font-medium text-theme-text">{{ $t('settings_page.maintenance_mode') }}</span>
                <span class="mt-1 block text-sm text-theme-textLight">{{ $t('settings_page.maintenance_mode_desc') }}</span>
              </span>
              <input
                v-model="form.maintenanceMode"
                type="checkbox"
                class="h-5 w-5 shrink-0 rounded border-theme-border"
                :disabled="saving"
              >
            </label>
          </div>
        </section>

        <div class="flex justify-end">
          <button type="submit" class="btn-primary" :disabled="saving">
            {{ saving ? $t('settings_page.saving') : $t('settings_page.save') }}
          </button>
        </div>
      </form>
    </main>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppNav from '@/comp/AppNav.vue'
import { settings_api } from '@/api'
import { showFlash } from '@/lib/flash'
import { errorText } from '@/lib/error'

const { t } = useI18n()

const form = reactive({
  platformName: '',
  platformEmail: '',
  platformDescription: '',
  maintenanceMode: false,
})

const loading = ref(true)
const saving = ref(false)
const errorMessage = ref(null)

async function loadSettings() {
  loading.value = true
  errorMessage.value = null

  try {
    const res = await settings_api.getSettings()
    const settings = res.data?.settings ?? {}
    form.platformName = settings.platform_name ?? ''
    form.platformEmail = settings.platform_email ?? ''
    form.platformDescription = settings.platform_description ?? ''
    form.maintenanceMode = settings.maintenance_mode === '1'
  } catch (err) {
    errorMessage.value = errorText(err, t('settings_page.failed_load'))
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  errorMessage.value = null

  try {
    const res = await settings_api.updateSettings({ ...form })
    showFlash(res.data?.successMessage ?? t('common.saved'))
  } catch (err) {
    errorMessage.value = errorText(err, t('settings_page.failed_save'))
  } finally {
    saving.value = false
  }
}

onMounted(loadSettings)
</script>
