<template>
  <div class="app-shell min-h-screen bg-theme-bg">
    <AppNav />

    <main class="w-full py-8 px-4 sm:px-6 lg:px-8 space-y-8">
      <div>
        <h1 class="text-3xl font-semibold text-theme-text">{{ $t('workspace_settings_page.title') }}</h1>
        <p class="text-theme-textLight mt-2">{{ $t('workspace_settings_page.subtitle') }}</p>
      </div>

      <div
        v-if="errorMessage"
        class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
      >
        {{ errorMessage }}
      </div>

      <section class="rounded-xl border border-theme-border bg-white shadow-sm overflow-hidden">
        <div class="border-b border-theme-border px-6 py-4">
          <h2 class="text-lg font-semibold text-theme-text">
            {{ $t('workspace_settings_page.general') }}
          </h2>
          <p class="mt-1 text-sm text-theme-textLight">
            {{ $t('workspace_settings_page.general_desc') }}
          </p>
        </div>

        <form class="flex flex-wrap items-end gap-3 p-6" @submit.prevent="handleSave">
          <div class="min-w-0 flex-1" style="min-width: 200px;">
            <label for="workspace-name" class="block text-sm font-medium text-theme-text mb-1.5">{{ $t('workspace_settings_page.name') }}</label>
            <input
              id="workspace-name"
              v-model="workspaceName"
              type="text"
              required
              minlength="2"
              maxlength="60"
              class="input-field"
              :disabled="saving"
            >
          </div>
          <button type="submit" class="btn-primary shrink-0" :disabled="saving">
            {{ saving ? $t('workspace_settings_page.saving') : $t('workspace_settings_page.save') }}
          </button>
        </form>
      </section>

      <section class="rounded-xl border border-theme-border bg-white shadow-sm overflow-hidden">
        <div class="border-b border-theme-border px-6 py-4">
          <h2 class="text-lg font-semibold text-theme-text">
            {{ $t('workspace_settings_page.identifiers') }}
          </h2>
          <p class="mt-1 text-sm text-theme-textLight">
            {{ $t('workspace_settings_page.identifiers_desc') }}
          </p>
        </div>

        <div class="p-6">
          <label class="form-label">{{ $t('workspace_settings_page.id') }}</label>
          <div class="flex items-center gap-2">
            <input
              :value="workspace?.id ?? ''"
              type="text"
              readonly
              class="input-field bg-theme-bg text-theme-textLight font-mono text-sm"
            >
            <button
              type="button"
              class="btn-secondary shrink-0"
              @click="copyText(workspace?.id, 'id')"
            >
              {{
                copiedField === 'id'
                  ? $t('workspace_settings_page.copied')
                  : $t('workspace_settings_page.copy')
              }}
            </button>
          </div>
          <p v-if="copyError" class="mt-2 text-sm text-red-600">{{ copyError }}</p>
        </div>
      </section>

    </main>

  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppNav from '@/comp/AppNav.vue'
import { showFlash } from '@/lib/flash'
import { errorText } from '@/lib/error'
import { workspace_api } from '@/api'
import { loadWorkspaceFromStorage, saveWorkspaceToStorage } from '@/utils/storage'

const { t } = useI18n()

const workspaceId = computed(() => loadWorkspaceFromStorage()?.id)
const workspace = ref(null)
const workspaceName = ref('')
const saving = ref(false)
const errorMessage = ref(null)

const copiedField = ref(null)
const copyError = ref(null)

async function loadWorkspace() {
  const res = await workspace_api.get(workspaceId.value)
  workspace.value = res.data
  workspaceName.value = res.data.name
}

async function loadAll() {
  errorMessage.value = null

  try {
    await loadWorkspace()
  } catch (err) {
    errorMessage.value = errorText(err, t('workspace_settings_page.failed_load_workspace'))
  }
}

async function handleSave() {
  saving.value = true
  errorMessage.value = null

  try {
    const res = await workspace_api.update(workspaceId.value, { name: workspaceName.value.trim() })
    workspace.value = res.data
    workspaceName.value = res.data.name
    saveWorkspaceToStorage({ ...loadWorkspaceFromStorage(), ...res.data })
    showFlash(t('workspace_settings_page.workspace_saved'))
  } catch (err) {
    errorMessage.value = errorText(err, t('workspace_settings_page.failed_save_workspace'))
  } finally {
    saving.value = false
  }
}

async function copyText(value, field) {
  copyError.value = null

  try {
    await navigator.clipboard.writeText(value ?? '')
    copiedField.value = field
    setTimeout(() => {
      if (copiedField.value === field) copiedField.value = null
    }, 2000)
  } catch (err) {
    copyError.value = t('workspace_settings_page.copy_failed')
  }
}

onMounted(loadAll)
</script>
