import { createRouter, createWebHistory } from 'vue-router'
import { loadUserFromStorage, loadWorkspaceFromStorage } from '@/utils/storage'
import { canManageWorkspace } from '@/lib/permission'

const routes = [
  {
    path: '/',
    redirect: '/login',
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresGuest: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Login to platform' }
  },
  {
    path: '/setup',
    name: 'Setup',
    component: () => import('@/views/Setup.vue'),
    meta: { requiresGuest: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Setup platform' }
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { requiresAuth: true, requiresWorkspace: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Platform dashboard' }
  },
  {
    path: '/select-workspace',
    name: 'SwitchWorkspaces',
    component: () => import('@/views/SelectWorkspace.vue'),
    meta: { requiresAuth: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Choose or create a workspace' }
  },
  {
    path: '/workspaces',
    name: 'Workspaces',
    component: () => import('@/views/Workspaces.vue'),
    meta: { requiresAuth: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Manage your workspaces' }
  },
  {
    path: '/members',
    name: 'Members',
    component: () => import('@/views/Members.vue'),
    meta: { requiresAuth: true, requiresWorkspace: true, requiresWorkspaceAdmin: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Workspace members' }
  },
  {
    path: '/settings',
    name: 'WorkspaceSettings',
    component: () => import('@/views/WorkspaceSettings.vue'),
    meta: { requiresAuth: true, requiresWorkspace: true, requiresWorkspaceAdmin: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Workspace settings' }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/views/Profile.vue'),
    meta: { requiresAuth: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Your account profile' }
  },
  {
    path: '/users',
    name: 'Users',
    component: () => import('@/views/Users.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Platform users' }
  },
  {
    path: '/platform',
    name: 'PlatformSettings',
    component: () => import('@/views/PlatformSettings.vue'),
    meta: { requiresAuth: true, requiresAdmin: true, title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System', description: 'Platform settings' }
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue'),
    meta: { title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System' }
  },
  {
    path: '/500',
    name: 'ServerError',
    component: () => import('@/views/ServerError.vue'),
    meta: { title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System' }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFoundCatchAll',
    component: () => import('@/views/NotFound.vue'),
    meta: { title: 'Picket - A Self-Hosted Camera Monitoring and Surveillance System' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    }
    return { top: 0 }
  },
})

function isSafeRedirect(redirect) {
  return typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')
}

// Navigation guard - reads auth state directly from storage
router.beforeEach((to) => {
  const currentUser = loadUserFromStorage()
  const isAuthenticated = !!currentUser

  if (to.meta.requiresAuth && !isAuthenticated) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresGuest && isAuthenticated) {
    const redirect = to.query.redirect
    return isSafeRedirect(redirect) ? redirect : '/select-workspace'
  }
  if (to.meta.requiresWorkspace && !loadWorkspaceFromStorage()) {
    return '/select-workspace'
  }
  if (to.meta.requiresAdmin && currentUser?.role !== 'admin') {
    return '/404'
  }
  if (to.meta.requiresWorkspaceAdmin && !canManageWorkspace(currentUser, loadWorkspaceFromStorage())) {
    return '/404'
  }
})

router.afterEach((to) => {
  document.title = to.meta.title ? (to.meta.title.startsWith("Picket") ? to.meta.title : `${to.meta.title} - Picket`) : "Picket - Email Inbox API for AI Agents"
})

export default router
