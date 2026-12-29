import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createAppI18n } from '@/lib/i18n'
import ObjectivePage from '@/pages/ObjectivePage.vue'

const program = { id: 'p', identifier: 'PRG', name: 'Programa', is_program: true }
const child = { id: 'c', identifier: 'HIJ', name: 'Hijo', is_program: false }

async function render(manage: boolean) {
  const objective = {
    id: 'o', title: 'Meta', status: 'borrador', scope: 'organizacion', owner: { name: 'Ana', id: 'a' },
    version: 3, period_start: '2026-01-01', period_end: '2026-12-31', progress: 0,
    description: { type: 'doc', content: [] }, key_results: [], milestones: [], can: { manage },
    projects: [{ ...program, inherited: false }, { ...child, inherited: true, program_keys: ['PRG'] }], hidden_projects: 1,
  }
  const request = vi.fn(async (url: string, init: RequestInit) => {
    if (url.startsWith('/api/projects?')) {
      const page = Number(new URL(url, 'http://localhost').searchParams.get('page'))
      return Response.json({ page, page_size: 1, total: 2, items: [page === 1 ? program : child] })
    }
    if (init.method === 'PATCH') return Response.json({ ...objective, title: 'Nueva meta', version: 4 })
    return Response.json(objective)
  })
  vi.stubGlobal('fetch', request)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:path(.*)*', component: {} }] })
  await router.push('/objectives/o')
  const wrapper = mount(ObjectivePage, {
    props: { id: 'o' },
    global: {
      plugins: [router, createAppI18n(), [VueQueryPlugin, { queryClient: new QueryClient() }]],
      stubs: { RichTextView: true },
    },
  })
  await flushPromises()
  return { wrapper, request }
}

afterEach(() => vi.unstubAllGlobals())

describe('cobertura del objetivo', () => {
  it('permite fijar el proyecto heredado de la segunda página y excluye vínculos directos', async () => {
    const { wrapper, request } = await render(true)
    const rows = wrapper.findAll('[data-testid=objective-project]')
    expect(rows[0]!.find('button').exists()).toBe(true)
    expect(rows[1]!.text()).toContain('Por programa PRG')
    expect(rows[1]!.find('button').exists()).toBe(false)
    const picker = wrapper.get('select[aria-label="Elige un programa o proyecto"]')
    expect(picker.text()).not.toContain('PRG')
    await wrapper.get('input[type=search]').setValue('hij')
    expect(picker.text()).toContain('HIJ')
    await picker.setValue('c')
    await wrapper.findAll('form').at(-1)!.trigger('submit')
    await flushPromises()
    expect(request).toHaveBeenCalledWith('/api/objectives/o/projects', expect.objectContaining({ method: 'POST', body: '{"id":"c"}' }))
    wrapper.unmount()
  })

  it('actualiza con la versión original y conserva el responsable', async () => {
    const { wrapper, request } = await render(true)
    await wrapper.findAll('button').find((b) => b.text() === 'Editar objetivo')!.trigger('click')
    const form = wrapper.get('form')
    await form.get('input').setValue('Nueva meta')
    await form.trigger('submit')
    await flushPromises()
    const patch = request.mock.calls.find(([, init]) => init.method === 'PATCH')!
    expect(JSON.parse(String(patch[1].body))).toMatchObject({ version: 3, title: 'Nueva meta', owner_id: 'a' })
    expect(wrapper.get('h1').text()).toBe('Nueva meta')
    wrapper.unmount()
  })

  it('en lectura muestra el contador y no pide el catálogo ni ofrece edición', async () => {
    const { wrapper, request } = await render(false)
    expect(wrapper.get('[data-testid=objective-hidden]').text()).toContain('1 proyecto')
    expect(wrapper.find('form').exists()).toBe(false)
    expect(request).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
})
