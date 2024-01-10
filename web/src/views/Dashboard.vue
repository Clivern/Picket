<template>
  <div class="app-shell min-h-screen bg-theme-bg">
    <AppNav />

    <main class="w-full space-y-6 px-4 py-8 sm:px-6 lg:px-8">
      <div class="flex flex-wrap items-end gap-4">
        <div class="min-w-[200px] flex-1">
          <h1 class="text-2xl font-semibold tracking-tight text-theme-text sm:text-3xl">{{ $t('dashboard.title') }}</h1>
          <p class="mt-2 text-sm text-theme-textLight">{{ $t('monitor.subtitle') }}</p>
        </div>

        <div class="flex flex-wrap gap-2">
          <button
            v-for="f in filters"
            :key="f.key"
            type="button"
            class="rounded-full border px-3 py-1.5 text-sm"
            :class="activeFilter === f.key ? 'border-theme-text bg-theme-hover font-medium text-theme-text' : 'border-theme-border bg-transparent text-theme-text'"
            @click="activeFilter = f.key"
          >
            {{ f.label }} {{ f.count }}
          </button>
        </div>
      </div>

      <div
        v-if="loadError"
        class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
        role="alert"
      >
        {{ loadError }}
      </div>

      <div
        v-if="loading"
        class="rounded-xl border border-theme-border bg-white p-10 text-center text-sm text-theme-textLight shadow-sm"
      >
        {{ $t('monitor.loading') }}
      </div>

      <div
        v-else-if="cameras.length === 0"
        class="flex flex-col items-start"
      >
        <div v-if="canManage" class="w-full max-w-md">
          <div class="flex h-full flex-col overflow-hidden rounded-xl border-2 border-dashed border-theme-border transition-colors hover:border-theme-text">
          <button type="button" class="flex flex-1 w-full flex-col text-left" @click="openAdd">
            <div class="flex aspect-square w-full flex-col items-center justify-center gap-3 text-base font-medium text-theme-textLight transition-colors hover:text-theme-text">
              <svg class="h-12 w-12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                <path d="M12 5v14M5 12h14" stroke-linecap="round" />
              </svg>
              {{ $t('monitor.add_camera') }}
            </div>
            <div class="flex flex-1 items-center p-3.5">
              <span class="block h-6 w-full" />
            </div>
          </button>
        </div>
        </div>
      </div>

      <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4">
        <article
          v-for="cam in visibleCameras"
          :key="cam.id"
          class="overflow-hidden rounded-xl border border-theme-border bg-white shadow-sm transition-shadow hover:shadow-md"
        >
          <button type="button" class="block w-full text-left" @click="openCamera(cam)">
            <div class="relative flex aspect-square items-center justify-center overflow-hidden bg-black">
              <CameraPreview
                v-if="isRunning(cam) && cam.status === 'live'"
                :src="camera_api.liveUrl(workspaceId, cam.id)"
                class="h-full w-full"
              />
              <button
                v-else-if="cam.status === 'live'"
                type="button"
                class="play-btn"
                :title="$t('monitor.run')"
                :aria-label="$t('monitor.run')"
                @click.stop="toggleRun(cam)"
              >
                <svg viewBox="0 0 24 24" class="h-6 w-6 fill-current" aria-hidden="true"><path d="M8 5v14l11-7z" /></svg>
              </button>
              <span v-else class="text-sm tracking-[0.08em] text-[#5b6572]">{{ $t('monitor.no_signal') }}</span>
              <span
                class="absolute left-2 top-2 inline-flex items-center gap-1.5 rounded bg-black/60 px-2 py-0.5 text-xs font-medium"
                :class="cam.status === 'live' ? 'text-[#8fd6a8]' : 'text-[#f0a07a]'"
              >
                <span
                  class="inline-block h-2 w-2 rounded-full"
                  :style="{ background: cam.status === 'live' ? '#3fb97a' : '#e0734b' }"
                />
                {{ cam.status === 'live' ? $t('monitor.live') : $t('monitor.offline') }}
              </span>
            </div>
            <div class="flex items-center justify-between gap-3 p-3.5">
              <div class="min-w-0">
                <span class="block truncate text-base font-semibold tracking-tight text-theme-text">{{ cam.name }}</span>
                <span class="mt-0.5 block text-xs text-theme-textLight">{{ cardDate(cam.createdAt) }}</span>
              </div>
              <button
                v-if="cam.status === 'live' && isRunning(cam)"
                type="button"
                class="play-btn-sm"
                :title="$t('monitor.stop')"
                :aria-label="$t('monitor.stop')"
                @click.stop="toggleRun(cam)"
              >
                <svg viewBox="0 0 24 24" class="h-4 w-4 fill-current" aria-hidden="true"><path d="M6 6h12v12H6z" /></svg>
              </button>
            </div>
          </button>
        </article>

        <div v-if="canManage">
          <div class="flex h-full flex-col overflow-hidden rounded-xl border-2 border-dashed border-theme-border transition-colors hover:border-theme-text">
          <button type="button" class="flex flex-1 w-full flex-col text-left" @click="openAdd">
            <div class="flex aspect-square w-full flex-col items-center justify-center gap-3 text-base font-medium text-theme-textLight transition-colors hover:text-theme-text">
              <svg class="h-12 w-12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                <path d="M12 5v14M5 12h14" stroke-linecap="round" />
              </svg>
              {{ $t('monitor.add_camera') }}
            </div>
            <div class="flex flex-1 items-center p-3.5">
              <span class="block h-6 w-full" />
            </div>
          </button>
        </div>
        </div>
      </div>
    </main>

    <BaseModal
      :open="selectedCamera !== null"
      :title="selectedCamera?.name ?? ''"
      size="2xl"
      @close="closeCamera"
    >
      <template #actions>
        <button type="button" class="icon-btn shrink-0" :title="$t('common.close')" :aria-label="$t('common.close')" @click="closeCamera">
          <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
        </button>
      </template>

      <div class="mt-4 flex flex-wrap items-center gap-2 text-xs">
        <span
          class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 font-medium"
          :class="selectedCamera?.status === 'live' ? 'bg-green-50 text-green-700' : 'bg-orange-50 text-orange-700'"
        >
          <span
            class="inline-block h-2 w-2 rounded-full"
            :style="{ background: selectedCamera?.status === 'live' ? '#3fb97a' : '#e0734b' }"
          />
          {{ selectedCamera?.status === 'live' ? $t('monitor.live') : $t('monitor.offline') }}
        </span>
        <span
          v-if="selectedCamera?.recording"
          class="inline-flex items-center gap-1.5 rounded-full bg-theme-hover px-2.5 py-1 font-medium text-theme-text"
        >
          <span class="inline-block h-2 w-2 rounded-full bg-red-500" />
          {{ $t('monitor.recording') }}
        </span>
        <span class="text-theme-textLight">
          {{ selectedCamera ? cardDate(selectedCamera.createdAt) : "" }}
        </span>
      </div>

      <p v-if="selectedCamera?.description" class="mt-3 whitespace-pre-line text-sm text-theme-text">
        {{ selectedCamera.description }}
      </p>

      <div class="relative mt-4 aspect-video w-full overflow-hidden rounded-xl bg-black">
        <CameraPreview
          v-if="selectedCamera && isRunning(selectedCamera) && selectedCamera.status === 'live'"
          :src="camera_api.liveUrl(workspaceId, selectedCamera.id)"
          controls
          class="h-full w-full"
        />
        <div v-else class="flex h-full items-center justify-center">
          <button
            v-if="selectedCamera?.status === 'live'"
            type="button"
            class="play-btn play-btn-lg"
            :title="$t('monitor.run')"
            :aria-label="$t('monitor.run')"
            @click="toggleRun(selectedCamera)"
          >
            <svg viewBox="0 0 24 24" class="h-10 w-10 fill-current" aria-hidden="true"><path d="M8 5v14l11-7z" /></svg>
          </button>
          <span v-else class="text-sm tracking-[0.08em] text-[#5b6572]">{{ $t('monitor.no_signal') }}</span>
        </div>
      </div>

      <div class="mt-6 flex flex-wrap items-center justify-between gap-3 border-t border-theme-border pt-5">
        <button
          v-if="selectedCamera?.status === 'live' && isRunning(selectedCamera)"
          type="button"
          class="play-btn-sm"
          :title="$t('monitor.stop')"
          :aria-label="$t('monitor.stop')"
          @click="toggleRun(selectedCamera)"
        >
          <svg viewBox="0 0 24 24" class="h-4 w-4 fill-current" aria-hidden="true"><path d="M6 6h12v12H6z" /></svg>
        </button>
        <span v-else />
        <div v-if="canManage" class="flex gap-2">
          <button type="button" class="icon-btn" :title="$t('monitor.detail_edit')" :aria-label="$t('monitor.detail_edit')" @click="openEdit">
            <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 20h4L19 9l-4-4L4 16z" /></svg>
          </button>
          <button type="button" class="icon-btn icon-btn-danger" :title="$t('monitor.detail_delete')" :aria-label="$t('monitor.detail_delete')" @click="confirmDeleteOpen = true">
            <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
          </button>
        </div>
      </div>
    </BaseModal>

    <ConfirmModal
      :open="confirmDeleteOpen"
      :title="$t('monitor.delete_title')"
      :message="$t('monitor.delete_confirm', { name: selectedCamera?.name ?? '' })"
      :error="deleteError"
      :busy="deleting"
      :confirm-label="$t('monitor.detail_delete')"
      :busy-label="$t('monitor.deleting')"
      @cancel="confirmDeleteOpen = false"
      @confirm="removeCamera"
    />

    <BaseModal
      :open="showAdd"
      :title="$t('monitor.add_title')"
      :description="$t('monitor.add_desc')"
      :error="addError"
      size="lg"
      @close="closeAdd"
    >
      <form class="mt-5 space-y-5" @submit.prevent="submitAdd">
        <div>
          <label for="add-name" class="form-label">{{ $t('monitor.name') }}</label>
          <input
            id="add-name"
            v-model="addForm.name"
            type="text"
            required
            maxlength="60"
            :placeholder="$t('monitor.name_placeholder')"
            class="input-field"
            :disabled="adding"
          >
        </div>

        <div>
          <label for="add-description" class="form-label">{{ $t('monitor.description') }}</label>
          <textarea
            id="add-description"
            v-model="addForm.description"
            rows="2"
            maxlength="255"
            class="input-field"
            :disabled="adding"
          />
        </div>

        <div>
          <label for="add-rtsp" class="form-label">{{ $t('monitor.rtsp_url') }}</label>
          <input
            id="add-rtsp"
            v-model="addForm.rtspUrl"
            type="text"
            required
            pattern="rtsp://.+"
            maxlength="1024"
            :title="$t('monitor.rtsp_hint')"
            placeholder="rtsp://user:pass@192.168.1.20:554/stream"
            class="input-field"
            :disabled="adding"
          >
          <p class="mt-1.5 text-xs text-theme-textLight">{{ $t('monitor.rtsp_hint') }}</p>
        </div>

        <label class="flex items-center gap-2 text-sm text-theme-text">
          <input v-model="addForm.recording" type="checkbox" :disabled="adding" class="h-4 w-4">
          {{ $t('monitor.record_footage') }}
        </label>

        <div class="flex justify-end gap-3">
          <button type="button" class="btn-secondary" :disabled="adding" @click="closeAdd">
            {{ $t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary" :disabled="adding">
            {{ adding ? $t('monitor.saving') : $t('monitor.save') }}
          </button>
        </div>
      </form>
    </BaseModal>

    <BaseModal
      :open="showEdit"
      :title="$t('monitor.edit_title')"
      :description="$t('monitor.edit_desc')"
      :error="editError"
      size="sm"
      @close="closeEdit"
    >
      <form class="mt-5 space-y-5" @submit.prevent="submitEdit">
        <div>
          <label for="edit-name" class="form-label">{{ $t('monitor.name') }}</label>
          <input
            id="edit-name"
            v-model="editForm.name"
            type="text"
            required
            maxlength="60"
            class="input-field"
            :disabled="saving"
          >
        </div>

        <div>
          <label for="edit-description" class="form-label">{{ $t('monitor.description') }}</label>
          <textarea
            id="edit-description"
            v-model="editForm.description"
            rows="2"
            maxlength="255"
            class="input-field"
            :disabled="saving"
          />
        </div>

        <div>
          <label for="edit-rtsp" class="form-label">{{ $t('monitor.rtsp_url') }}</label>
          <input
            id="edit-rtsp"
            v-model="editForm.rtspUrl"
            type="text"
            required
            pattern="rtsp://.+"
            maxlength="1024"
            :title="$t('monitor.rtsp_hint')"
            class="input-field"
            :disabled="saving"
          >
          <p class="mt-1.5 text-xs text-theme-textLight">{{ $t('monitor.rtsp_hint') }}</p>
        </div>

        <label class="flex items-center gap-2 text-sm text-theme-text">
          <input v-model="editForm.recording" type="checkbox" :disabled="saving" class="h-4 w-4">
          {{ $t('monitor.record_footage') }}
        </label>

        <div class="flex justify-end gap-3">
          <button type="button" class="btn-secondary" :disabled="saving" @click="closeEdit">
            {{ $t('common.cancel') }}
          </button>
          <button type="submit" class="btn-primary" :disabled="saving">
            {{ saving ? $t('monitor.saving_edit') : $t('monitor.edit_save') }}
          </button>
        </div>
      </form>
    </BaseModal>
  </div>
</template>

<style scoped>
.play-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 3rem;
  width: 3rem;
  border-radius: 9999px;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
}

.play-btn:hover {
  background: rgba(0, 0, 0, 0.8);
}

.play-btn-lg {
  height: 4.5rem;
  width: 4.5rem;
}

.play-btn-sm {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 2rem;
  width: 2rem;
  flex-shrink: 0;
  border-radius: 9999px;
  border: 1px solid var(--color-theme-border, #e5e7eb);
  color: inherit;
}

.play-btn-sm:hover {
  background: var(--color-theme-hover, #f3f4f6);
}

.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 2.25rem;
  width: 2.25rem;
  border-radius: 0.5rem;
  border: 1px solid var(--color-theme-border, #e5e7eb);
  color: inherit;
}

.icon-btn:hover {
  background: var(--color-theme-hover, #f3f4f6);
}

.icon-btn-danger {
  color: #b91c1c;
}
</style>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppNav from '@/comp/AppNav.vue'
import BaseModal from '@/comp/BaseModal.vue'
import ConfirmModal from '@/comp/ConfirmModal.vue'
import CameraPreview from '@/comp/CameraPreview.vue'
import { camera_api } from '@/api'
import { isCategoryAllowed } from '@/lib/cookies'
import { loadWorkspaceFromStorage } from '@/utils/storage'
import { showFlash } from '@/lib/flash'
import { errorText } from '@/lib/error'

const { t } = useI18n()

const workspace = loadWorkspaceFromStorage()
const workspaceId = workspace.id
const canManage = workspace.role !== 'readonly'

const cameras = ref([])
const loading = ref(true)
const loadError = ref(null)
const activeFilter = ref('all')

// Cameras whose live preview is playing. Live cameras start playing when the page loads; Stop pauses them.
const running = reactive(new Set())

const selectedCamera = ref(null)

const confirmDeleteOpen = ref(false)
const deleting = ref(false)
const deleteError = ref(null)

const showAdd = ref(false)
const adding = ref(false)
const addError = ref(null)
const addForm = reactive({ name: '', description: '', rtspUrl: '', recording: false })

const showEdit = ref(false)
const saving = ref(false)
const editError = ref(null)
const editForm = reactive({ name: '', description: '', rtspUrl: '', recording: true })

const onlineCount = computed(() => cameras.value.filter((c) => c.status === 'live').length)
const offlineCount = computed(() => cameras.value.length - onlineCount.value)

const filters = computed(() => [
  { key: 'all', label: t('monitor.filter_all'), count: cameras.value.length },
  { key: 'online', label: t('monitor.filter_online'), count: onlineCount.value },
  { key: 'offline', label: t('monitor.filter_offline'), count: offlineCount.value },
])

const visibleCameras = computed(() => {
  if (activeFilter.value === 'online') return cameras.value.filter((c) => c.status === 'live')
  if (activeFilter.value === 'offline') return cameras.value.filter((c) => c.status !== 'live')
  return cameras.value
})

function isRunning(camera) {
  return running.has(camera.id)
}

// Short date and time for a camera card, e.g. "Dec 29, 2026 · 10:01 PM".
function cardDate(iso) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const date = d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
  const time = d.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' })
  return `${date} · ${time}`
}

// Cameras the user stopped, remembered per workspace in a preferences cookie.
function stoppedCookieName() {
  return `picket_stopped_${workspaceId}`
}

function readStoppedIds() {
  if (!isCategoryAllowed('preferences')) return new Set()
  const match = document.cookie.split('; ').find((c) => c.startsWith(`${stoppedCookieName()}=`))
  if (!match) return new Set()
  try {
    return new Set(JSON.parse(decodeURIComponent(match.slice(stoppedCookieName().length + 1))))
  } catch (_) {
    return new Set()
  }
}

function writeStoppedIds() {
  if (!isCategoryAllowed('preferences')) return
  const stopped = cameras.value
    .filter((c) => c.status === 'live' && !running.has(c.id))
    .map((c) => c.id)
  document.cookie = `${stoppedCookieName()}=${encodeURIComponent(JSON.stringify(stopped))}; path=/; max-age=31536000; SameSite=Lax`
}

function toggleRun(camera) {
  if (running.has(camera.id)) {
    running.delete(camera.id)
  } else {
    running.add(camera.id)
  }
  writeStoppedIds()
}

async function loadCameras() {
  loading.value = true
  loadError.value = null

  try {
    const res = await camera_api.list(workspaceId)
    cameras.value = res.data.cameras
    running.clear()
    const stopped = readStoppedIds()
    cameras.value.filter((c) => c.status === 'live' && !stopped.has(c.id)).forEach((c) => running.add(c.id))
  } catch (err) {
    loadError.value = errorText(err, t('monitor.failed_load'))
  } finally {
    loading.value = false
  }
}

function openCamera(camera) {
  selectedCamera.value = camera
}

function closeCamera() {
  selectedCamera.value = null
}

function openAdd() {
  addError.value = null
  showAdd.value = true
}

function closeAdd() {
  showAdd.value = false
  addForm.name = ''
  addForm.description = ''
  addForm.rtspUrl = ''
  addForm.recording = false
}

async function submitAdd() {
  adding.value = true
  addError.value = null

  try {
    const res = await camera_api.create(workspaceId, {
      name: addForm.name.trim(),
      description: addForm.description.trim(),
      rtspUrl: addForm.rtspUrl.trim(),
      recording: addForm.recording,
    })
    cameras.value = [...cameras.value, res.data]
    closeAdd()
    showFlash(t('monitor.created'))
  } catch (err) {
    addError.value = errorText(err, t('monitor.failed_create'))
  } finally {
    adding.value = false
  }
}

async function openEdit() {
  editError.value = null
  editForm.name = selectedCamera.value.name
  editForm.description = selectedCamera.value.description
  editForm.rtspUrl = ''
  editForm.recording = selectedCamera.value.recording
  showEdit.value = true

  try {
    const res = await camera_api.get(workspaceId, selectedCamera.value.id)
    editForm.rtspUrl = res.data.rtspUrl ?? ''
  } catch (err) {
    editError.value = errorText(err, t('monitor.failed_update'))
  }
}

function closeEdit() {
  showEdit.value = false
}

async function submitEdit() {
  saving.value = true
  editError.value = null

  try {
    const id = selectedCamera.value.id
    const res = await camera_api.update(workspaceId, id, {
      name: editForm.name.trim(),
      description: editForm.description.trim(),
      rtspUrl: editForm.rtspUrl.trim(),
      recording: editForm.recording,
    })
    cameras.value = cameras.value.map((c) => (c.id === id ? res.data : c))
    selectedCamera.value = res.data
    closeEdit()
    showFlash(t('monitor.updated'))
  } catch (err) {
    editError.value = errorText(err, t('monitor.failed_update'))
  } finally {
    saving.value = false
  }
}

async function removeCamera() {
  deleting.value = true
  deleteError.value = null

  try {
    const removedId = selectedCamera.value.id
    await camera_api.remove(workspaceId, removedId)
    cameras.value = cameras.value.filter((c) => c.id !== removedId)
    running.delete(removedId)
    confirmDeleteOpen.value = false
    selectedCamera.value = null
    showFlash(t('monitor.deleted'))
  } catch (err) {
    deleteError.value = errorText(err, t('monitor.failed_delete'))
  } finally {
    deleting.value = false
  }
}

onMounted(loadCameras)
</script>
