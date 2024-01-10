<template>
  <nav class="sticky top-0 z-30 border-b border-theme-border bg-white">
    <div class="w-full px-4 sm:px-6 lg:px-8">
      <div class="flex h-14 justify-between">
        <div class="flex items-center">
          <router-link to="/dashboard" class="shrink-0 text-theme-text">
            <AppLogo :alt="$t('common.logo_alt')" class="h-8 w-auto" />
          </router-link>
          <div class="hidden md:ml-8 md:flex md:space-x-1">
            <router-link
              v-for="item in navItems"
              :key="item.to"
              :to="item.to"
              :class="[isActive(item.to) ? 'nav-link-active' : 'nav-link']"
            >
              {{ item.label }}
            </router-link>
          </div>
        </div>

        <div class="relative flex items-center" ref="dropdownRef">
          <button
            type="button"
            @click.stop="toggleDropdown"
            class="flex h-8 w-8 items-center justify-center rounded-full hover:bg-theme-hover focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-800"
            :aria-expanded="open"
            aria-haspopup="true"
            :aria-label="isMobile ? $t('nav.menu') : $t('nav.user_menu')"
          >
            <img :src="user?.avatar ?? ''" :alt="user?.email ?? ''" class="h-7 w-7 rounded-full bg-primary-200 object-cover">
          </button>

          <Transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="opacity-0 scale-95"
            enter-to-class="opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="opacity-100 scale-100"
            leave-to-class="opacity-0 scale-95"
          >
            <div
              v-show="open"
              class="absolute right-0 top-full z-50 mt-2 w-56 max-h-[24rem] overflow-y-auto rounded-lg border border-theme-border bg-white py-1 shadow-lg origin-top-right focus:outline-none"
              role="menu"
            >
              <!-- Page links move here on small screens, where the top bar shows no links -->
              <div v-if="isMobile" class="border-b border-theme-border py-1">
                <router-link
                  v-for="item in navItems"
                  :key="item.to"
                  :to="item.to"
                  :class="[isActive(item.to) ? 'bg-theme-hover text-theme-text' : 'text-theme-text hover:bg-theme-hover']"
                  class="block px-4 py-2 text-sm font-medium"
                  role="menuitem"
                  @click="open = false"
                >
                  {{ item.label }}
                </router-link>
              </div>

              <div class="border-b border-theme-border px-4 py-3">
                <p v-if="user?.name" class="truncate text-sm font-semibold text-theme-text">
                  {{ user.name }}
                </p>
                <p class="truncate text-sm" :class="user?.name ? 'text-theme-textLight' : 'text-theme-text'">
                  {{ user?.email ?? '' }}
                </p>
              </div>

              <div class="py-1">
                <router-link
                  to="/profile"
                  class="block px-4 py-2 text-sm text-theme-text hover:bg-theme-hover"
                  role="menuitem"
                  @click="open = false"
                >
                  {{ $t('nav.profile') }}
                </router-link>
                <router-link
                  to="/select-workspace"
                  class="block px-4 py-2 text-sm text-theme-text hover:bg-theme-hover"
                  role="menuitem"
                  @click="open = false"
                >
                  {{ $t('nav.select_workspace') }}
                </router-link>
              </div>

              <div class="border-t border-theme-border py-1">
                <button
                  type="button"
                  class="block w-full px-4 py-2 text-left text-sm text-theme-text hover:bg-theme-hover"
                  role="menuitem"
                  @click="handleLogout"
                >
                  {{ $t('nav.logout') }}
                </button>
              </div>
            </div>
          </Transition>
        </div>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { auth_api } from '@/api'
import { user, clearUser } from '@/lib/auth'
import { canManageWorkspace } from '@/lib/permission'
import { loadWorkspaceFromStorage, removeWorkspaceFromStorage } from '@/utils/storage'
import { applyLocale, applyTheme, applyUserPreferences, readStoredLocale, readStoredTheme } from '@/lib/preferences'
import AppLogo from '@/comp/AppLogo.vue'

const route = useRoute()
const router = useRouter()
const dropdownRef = ref(null)
const open = ref(false)
const isMobile = ref(false)

const MOBILE_BREAKPOINT = 768

const { t } = useI18n()

function initPreferences() {
  if (user.value?.theme && user.value?.language) {
    applyUserPreferences(user.value)
    return
  }
  applyTheme(readStoredTheme())
  applyLocale(readStoredLocale())
}

const canManageWorkspaceNav = computed(() => canManageWorkspace(user.value, loadWorkspaceFromStorage()))

const navSections = computed(() => {
  const canManage = canManageWorkspaceNav.value
  const isAdmin = user.value?.role === 'admin'

  return [
    {
      key: 'overview',
      label: t('nav.overview'),
      items: [
        { to: '/dashboard', key: 'dashboard', label: t('nav.dashboard') },
      ],
    },
    {
      key: 'workspace',
      label: t('nav.workspace'),
      items: [
        { to: '/workspaces', key: 'workspaces', label: t('workspaces.title') },
        ...(canManage ? [
          { to: '/members', key: 'members', label: t('nav.members') },
          { to: '/settings', key: 'settings', label: t('nav.settings') },
        ] : []),
      ],
    },
    {
      key: 'administration',
      label: t('nav.administration'),
      items: [
        ...(isAdmin ? [
          { to: '/users', key: 'users', label: t('nav.users') },
          { to: '/platform', key: 'platform', label: t('nav.platform') },
        ] : []),
      ],
    },
  ].filter((section) => section.items.length)
})

const navItems = computed(() => navSections.value.flatMap((section) => section.items))

function isActive(path) {
  return route.path === path || (path !== '/dashboard' && route.path.startsWith(path + '/'))
}

function checkMobile() {
  isMobile.value = window.innerWidth < MOBILE_BREAKPOINT
}

function toggleDropdown() {
  open.value = !open.value
}

async function handleLogout() {
  open.value = false
  removeWorkspaceFromStorage()
  clearUser()

  try {
    await auth_api.logout()
  } catch (err) {
    console.error('Logout failed:', err)
  }
  router.push('/login')
}

function onClickOutside(event) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target)) {
    open.value = false
  }
}

onMounted(() => {
  initPreferences()
  checkMobile()
  window.addEventListener('resize', checkMobile)
  document.addEventListener('click', onClickOutside)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
  document.removeEventListener('click', onClickOutside)
})
</script>
