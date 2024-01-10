<template>
  <div class="app-shell min-h-screen bg-theme-bg">
    <AppNav />

    <main class="w-full py-8 px-4 sm:px-6 lg:px-8 space-y-8">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 class="text-3xl font-semibold text-theme-text">{{ $t('members_page.title') }}</h1>
          <p class="text-theme-textLight mt-2">{{ $t('members_page.subtitle') }}</p>
        </div>
        <button type="button" class="btn-primary" @click="openAdd">
          {{ $t('members_page.add_member') }}
        </button>
      </div>

      <div
        v-if="errorMessage"
        class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800"
      >
        {{ errorMessage }}
      </div>

      <div v-if="memberError" class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
        {{ memberError }}
      </div>

      <section class="rounded-xl bg-white border border-theme-border shadow-sm overflow-hidden">
        <div v-if="members.length === 0" class="p-8 text-center text-sm text-theme-textLight">
          {{ $t('members_page.no_members') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-theme-border">
            <thead class="bg-theme-bg">
              <tr>
                <th scope="col" class="px-4 py-5 text-left text-xs font-medium text-theme-textLight uppercase tracking-wide">{{ $t('members_page.name') }}</th>
                <th scope="col" class="px-4 py-5 text-left text-xs font-medium text-theme-textLight uppercase tracking-wide">{{ $t('members_page.role') }}</th>
                <th scope="col" class="px-4 py-5 text-left text-xs font-medium text-theme-textLight uppercase tracking-wide">{{ $t('members_page.joined') }}</th>
                <th scope="col" class="px-4 py-5 text-right text-xs font-medium text-theme-textLight uppercase tracking-wide">{{ $t('members_page.actions') }}</th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-theme-border">
              <tr v-for="member in members" :key="member.userId" class="hover:bg-theme-hover/50">
                <td class="px-4 py-3">
                  <div class="flex items-center gap-3">
                    <img :src="member.avatar" :alt="member.email" class="h-8 w-8 rounded-full">
                    <div class="min-w-0">
                      <p class="text-sm font-medium text-theme-text truncate">{{ member.name }}</p>
                      <p class="text-xs text-theme-textLight truncate">{{ member.email }}</p>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-3 text-sm text-theme-text">
                  <select
                    v-if="member.role !== ROLE_OWNER"
                    :value="member.role"
                    class="input-field py-1"
                    :aria-label="$t('members_page.role')"
                    @change="handleRoleChange(member, $event.target.value)"
                  >
                    <option v-for="role in assignableRoles" :key="role" :value="role">{{ roleLabel(role) }}</option>
                  </select>
                  <span v-else>{{ roleLabel(member.role) }}</span>
                </td>
                <td class="px-4 py-3 text-sm text-theme-textLight">{{ formatCreatedAt(member.createdAt, locale) }}</td>
                <td class="px-4 py-3 text-right whitespace-nowrap">
                  <button
                    v-if="member.role !== ROLE_OWNER"
                    type="button"
                    class="icon-btn icon-btn-danger"
                    :title="$t('members_page.remove')"
                    :aria-label="$t('members_page.remove')"
                    @click="removeModalMember = member"
                  >
                    <svg viewBox="0 0 24 24" class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

    </main>

    <div v-if="addOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 px-4" @click.self="closeAdd">
      <div class="w-full max-w-md rounded-xl border border-theme-border bg-white shadow-lg">
        <div class="border-b border-theme-border px-6 py-4">
          <h2 class="text-base font-semibold text-theme-text">{{ $t('members_page.add_member') }}</h2>
          <p class="mt-1 text-sm text-theme-textLight">{{ $t('members_page.add_member_desc') }}</p>
        </div>

        <form class="p-6 space-y-4" @submit.prevent="handleAddMember">
          <div>
            <label for="add-member-user" class="form-label">{{ $t('members_page.select_user') }}</label>
            <select
              id="add-member-user"
              v-model="addUserId"
              required
              class="input-field"
              :disabled="addingMember || candidates.length === 0"
            >
              <option value="" disabled>{{ $t('members_page.select_user_placeholder') }}</option>
              <option v-for="candidate in candidates" :key="candidate.userId" :value="candidate.userId">
                {{ candidate.name }} ({{ candidate.email }})
              </option>
            </select>
            <p v-if="candidates.length === 0" class="mt-2 text-sm text-theme-textLight">
              {{ $t('members_page.no_candidates') }}
            </p>
          </div>
          <div>
            <label for="add-member-role" class="form-label">{{ $t('members_page.role') }}</label>
            <select id="add-member-role" v-model="addRole" class="input-field" :disabled="addingMember">
              <option v-for="role in assignableRoles" :key="role" :value="role">{{ roleLabel(role) }}</option>
            </select>
          </div>

          <div v-if="addError" class="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-800">
            {{ addError }}
          </div>

          <div class="flex justify-end gap-3 pt-2">
            <button type="button" class="btn-secondary" :disabled="addingMember" @click="closeAdd">
              {{ $t('members_page.cancel') }}
            </button>
            <button type="submit" class="btn-primary disabled:opacity-50" :disabled="addingMember || !addUserId">
              {{ addingMember ? $t('members_page.adding') : $t('members_page.add_member_button') }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <ConfirmModal
      :open="!!removeModalMember"
      :title="$t('members_page.remove_title')"
      :message="$t('members_page.remove_confirm', { name: removeModalMember?.name })"
      :busy="removingMember"
      :confirm-label="$t('members_page.remove')"
      :busy-label="$t('members_page.removing')"
      @cancel="removeModalMember = null"
      @confirm="confirmRemoveMember"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppNav from '@/comp/AppNav.vue'
import ConfirmModal from '@/comp/ConfirmModal.vue'
import { showFlash } from '@/lib/flash'
import { errorText } from '@/lib/error'
import { workspace_members_api } from '@/api'
import { formatCreatedAt } from '@/utils/date'
import { loadWorkspaceFromStorage } from '@/utils/storage'

const ROLE_OWNER = 'owner'
const ROLES = ['admin', 'regular', 'readonly']

const { t, locale } = useI18n()

const workspaceId = computed(() => loadWorkspaceFromStorage()?.id)
const members = ref([])
const errorMessage = ref(null)

const memberError = ref(null)
const removeModalMember = ref(null)
const removingMember = ref(false)
const candidates = ref([])
const addUserId = ref('')
const addRole = ref('regular')
const addingMember = ref(false)
const addError = ref(null)
const addOpen = ref(false)

const assignableRoles = ROLES

function roleLabel(role) {
  return t(`members_page.role_${role}`)
}

async function loadMembers() {
  const res = await workspace_members_api.list(workspaceId.value, { limit: 100, offset: 0 })
  members.value = res.data.members ?? []
}

async function loadCandidates() {
  const res = await workspace_members_api.candidates(workspaceId.value)
  candidates.value = res.data.users ?? []
}

async function loadAll() {
  errorMessage.value = null

  try {
    await loadMembers()
    await loadCandidates()
  } catch (err) {
    errorMessage.value = errorText(err, t('members_page.failed_load'))
  }
}

function openAdd() {
  addUserId.value = ''
  addRole.value = 'regular'
  addError.value = null
  addOpen.value = true
}

function closeAdd() {
  if (!addingMember.value) addOpen.value = false
}

async function handleAddMember() {
  addingMember.value = true
  addError.value = null
  try {
    await workspace_members_api.add(workspaceId.value, {
      userId: addUserId.value,
      role: addRole.value,
    })
    addOpen.value = false
    await loadMembers()
    await loadCandidates()
    showFlash(t('members_page.member_added'))
  } catch (err) {
    addError.value = errorText(err, t('members_page.failed_add_member'))
  } finally {
    addingMember.value = false
  }
}

async function handleRoleChange(member, role) {
  memberError.value = null

  try {
    await workspace_members_api.updateRole(workspaceId.value, member.userId, { role })
    await loadMembers()
    showFlash(t('common.saved'))
  } catch (err) {
    memberError.value = errorText(err, t('members_page.failed_update_member'))
    await loadMembers()
  }
}

async function confirmRemoveMember() {
  const member = removeModalMember.value
  if (!member) return

  removingMember.value = true
  memberError.value = null

  try {
    await workspace_members_api.remove(workspaceId.value, member.userId)
    removeModalMember.value = null
    await loadMembers()
    await loadCandidates()
    showFlash(t('common.deleted'))
  } catch (err) {
    memberError.value = errorText(err, t('members_page.failed_remove_member'))
    removeModalMember.value = null
  } finally {
    removingMember.value = false
  }
}

onMounted(loadAll)
</script>
