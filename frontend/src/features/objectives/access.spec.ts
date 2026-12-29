import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import { createAppRouter } from '@/router'
import { useAuthStore } from '@/stores/auth'
import type { Me } from '@/types/api'

describe('acceso a objetivos', () => {
  it('abre listado y ficha a quien ve algún objetivo y devuelve a quien no ve ninguno', { timeout: 20_000 }, async () => {
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve(new Response('{}'))))
    setActivePinia(createPinia())
    useAuthStore().set({ id: 'u', name: 'A', roles: [], teams: [], permissions: ['work:read'], sees_objectives: true } as unknown as Me)
    const router = createAppRouter(createMemoryHistory())
    await router.push('/objectives')
    expect(router.currentRoute.value.name).toBe('objectives')
    await router.push('/objectives/x')
    expect(router.currentRoute.value.name).toBe('objective')
    useAuthStore().set({ id: 'u', name: 'A', roles: [], teams: [], permissions: ['work:read'], sees_objectives: false } as unknown as Me)
    await router.push('/objectives')
    expect(router.currentRoute.value.name).toBe('status')
    vi.unstubAllGlobals()
  })
})
