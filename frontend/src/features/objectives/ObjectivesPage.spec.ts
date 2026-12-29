import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createAppI18n } from '@/lib/i18n'
import ObjectivesPage from '@/pages/ObjectivesPage.vue'
import { useAuthStore } from '@/stores/auth'
import type { Me } from '@/types/api'

const row = {
  id: 'o', title: 'Meta', status: 'activo', scope: 'equipo', scope_team: { id: 't', name: 'BI' }, scope_project: null, owner: { id: 'a', name: 'Ana Gil' },
  period_start: '2020-01-01', period_end: '2020-12-31', progress: 60, key_results_total: 3, key_results_done: 1,
}

async function render(permissions: string[], items: unknown[] = [row]) {
  const request = vi.fn(async (_url: string, _init?: RequestInit) =>
    Response.json({ items, total: items.length, page: 1, page_size: 25, counts: { activo: items.length, borrador: 2, cerrado: 0, cancelado: 0 } }),
  )
  vi.stubGlobal('fetch', request)
  const pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore().set({ id: 'a', name: 'Ana Gil', roles: [], teams: [], permissions, sees_objectives: true } as unknown as Me)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:path(.*)*', component: {} }] })
  const wrapper = mount(ObjectivesPage, {
    global: { plugins: [pinia, router, createAppI18n(), [VueQueryPlugin, { queryClient: new QueryClient() }]] },
  })
  await flushPromises()
  return { wrapper, request }
}

afterEach(() => vi.unstubAllGlobals())

describe('listado de objetivos (spec 026)', () => {
  it('muestra ritmo, equipo y resultados cumplidos, y el alta solo al pedirla', async () => {
    const { wrapper } = await render(['objectives:create:team'])
    const text = wrapper.get('[data-testid=objective-row]').text()
    expect(text).toContain('BI')
    expect(text).toContain('1 de 3 resultados clave cumplidos')
    expect(wrapper.get('[data-testid=pace-state]').text()).toBe('40 puntos por detrás')
    expect(wrapper.find('form').exists()).toBe(false)
    await wrapper.get('[data-testid=objective-new]').trigger('click')
    expect(wrapper.find('[data-testid=objective-new-form]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('retira las filas y contadores de la sesión anterior al cambiar de cuenta', async () => {
    const { wrapper, request } = await render([])
    expect(wrapper.get('[data-testid=objective-row]').text()).toContain('Meta')
    let release!: (response: Response) => void
    request.mockImplementationOnce(() => new Promise<Response>((resolve) => { release = resolve }))
    const auth = useAuthStore()
    auth.set({ ...auth.me!, id: 'otra' })
    await flushPromises()
    expect(wrapper.find('[data-testid=objective-row]').exists()).toBe(false)
    expect(wrapper.get('[data-testid=objective-tab-borrador]').text()).not.toContain('2')
    release(Response.json({ items: [], total: 0, counts: {}, page: 1, page_size: 25 }))
    await flushPromises()
    expect(wrapper.find('[data-testid=objectives-empty]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('no ofrece el alta a un observador y filtra por estado y por responsable', async () => {
    const { wrapper, request } = await render([], [])
    expect(wrapper.find('[data-testid=objective-new]').exists()).toBe(false)
    expect(wrapper.get('[data-testid=objective-tab-borrador]').text()).toContain('2')
    expect(wrapper.get('[data-testid=objectives-empty]').text()).toContain('Todavía no hay objetivos')
    await wrapper.get('[data-testid=objective-tab-borrador]').trigger('click')
    await wrapper.get('input[type=checkbox]').setValue(true)
    await flushPromises()
    const query = new URL(String(request.mock.calls.at(-1)![0]), 'http://localhost').searchParams
    expect([query.get('status'), query.get('owner_id')]).toEqual(['borrador', 'a'])
    expect(wrapper.get('[data-testid=objectives-empty]').text()).toContain('Ningún objetivo cumple')
    wrapper.unmount()
  })
})
