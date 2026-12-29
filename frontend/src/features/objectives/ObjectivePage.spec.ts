import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createAppI18n } from '@/lib/i18n'
import ObjectivePage from '@/pages/ObjectivePage.vue'

const program = { id: 'p', identifier: 'PRG', name: 'Programa', is_program: true }
const child = { id: 'c', identifier: 'HIJ', name: 'Hijo', is_program: false }

const kr = {
  id: 'k', title: 'Satisfacción', unit: 'pts', start_value: 0, target_value: 10, current_value: 4, calc_mode: 'manual',
  position: 0, version: 2, progress: 40, linked_total: 0, linked_done: 0, links: [],
}

async function render(manage: boolean, extra: Record<string, unknown> = {}, failure = 0) {
  const objective = {
    id: 'o', title: 'Meta', status: 'borrador', scope: 'organizacion', owner: { name: 'Ana', id: 'a' },
    version: 3, period_start: '2026-01-01', period_end: '2026-12-31', progress: 0,
    description: { type: 'doc', content: [] }, key_results: [kr], milestones: [], observers: [{ id: 'z', name: 'Zoe Paz' }],
    can: { manage, status: manage }, scope_team: null, scope_project: null,
    projects: [{ ...program, inherited: false }, { ...child, inherited: true, program_keys: ['PRG'] }], hidden_projects: 1, ...extra,
  }
  const request = vi.fn(async (url: string, init: RequestInit) => {
    if (failure) return Response.json({ error: { code: 'not_found', message: '' } }, { status: failure })
    if (url.startsWith('/api/projects?')) {
      const page = Number(new URL(url, 'http://localhost').searchParams.get('page'))
      return Response.json({ page, page_size: 1, total: 2, items: [page === 1 ? program : child] })
    }
    if (url.startsWith('/api/users')) return Response.json({ items: [{ id: 'z', name: 'Zoe Paz' }, { id: 'n', name: 'Nico Gil' }], total: 2, page: 1, page_size: 20 })
    if (url.startsWith('/api/teams')) return Response.json([])
    if (init.method === 'PATCH') return Response.json({ ...objective, title: 'Nueva meta', version: 4 })
    return Response.json(objective)
  })
  vi.stubGlobal('fetch', request)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:path(.*)*', component: {} }] })
  await router.push('/objectives/o')
  const wrapper = mount(ObjectivePage, {
    props: { id: 'o' },
    global: {
      plugins: [router, createPinia(), createAppI18n(), [VueQueryPlugin, { queryClient: new QueryClient() }]],
      stubs: { RichTextView: true, RichTextEditor: true },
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
    await wrapper.get('[data-testid=coverage-add]').trigger('click')
    await flushPromises()
    const picker = wrapper.get('select[aria-label="Elige un programa o proyecto"]')
    expect(picker.text()).not.toContain('PRG')
    await wrapper.get('input[type=search]').setValue('hij')
    expect(picker.text()).toContain('HIJ')
    await picker.setValue('c')
    await wrapper.get('[data-testid=coverage-form]').trigger('submit')
    await flushPromises()
    expect(request).toHaveBeenCalledWith('/api/objectives/o/projects', expect.objectContaining({ method: 'POST', body: '{"id":"c"}' }))
    wrapper.unmount()
  })

  it('actualiza con la versión original y conserva el responsable', async () => {
    const { wrapper, request } = await render(true)
    expect(wrapper.find('form').exists()).toBe(false)
    await wrapper.get('[data-testid=objective-edit-open]').trigger('click')
    const form = wrapper.get('[data-testid=objective-edit]')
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
    // The observers are shown, without a way to change them (spec 026, RF-11, RF-14).
    expect(wrapper.get('[data-testid=observer]').text()).toContain('Zoe Paz')
    expect(wrapper.findAll('main button, [data-testid=observers] button, [data-testid=key-result] button')).toHaveLength(0)
    wrapper.unmount()
  })
})

describe('observadores y resultados clave (spec 026)', () => {
  it('designa a una persona aunque el objetivo esté cerrado, sin ofrecer a quien ya lo es', async () => {
    const { wrapper, request } = await render(false, { status: 'cerrado', can: { manage: false, status: true } })
    await wrapper.get('[data-testid=observer-add]').trigger('click')
    await wrapper.get('input[aria-label="Buscar persona"]').setValue('i')
    await vi.waitFor(() => expect(wrapper.find('[data-testid=observer-found]').exists()).toBe(true))
    const found = wrapper.findAll('[data-testid=observer-found] button')
    expect(found.map((b) => b.text())).toEqual(['Nico Gil'])
    await found[0]!.trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith('/api/objectives/o/observers', expect.objectContaining({ method: 'POST', body: '{"id":"n"}' }))
    await wrapper.get('button[aria-label="Quitar a Zoe Paz"]').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith('/api/objectives/o/observers/z', expect.objectContaining({ method: 'DELETE' }))
    wrapper.unmount()
  })

  it('pide confirmación para quitar un resultado clave', async () => {
    const { wrapper, request } = await render(true)
    const confirm = vi.fn(() => false)
    vi.stubGlobal('confirm', confirm)
    await wrapper.get('[data-testid=kr-remove]').trigger('click')
    expect(confirm).toHaveBeenCalledOnce()
    expect(request.mock.calls.some(([, init]) => init.method === 'DELETE')).toBe(false)
    confirm.mockReturnValue(true)
    await wrapper.get('[data-testid=kr-remove]').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith('/api/objectives/o/key-results/k', expect.objectContaining({ method: 'DELETE' }))
    wrapper.unmount()
  })

  it('edita la definición de un resultado clave y conserva su valor', async () => {
    const { wrapper, request } = await render(true)
    await wrapper.get('button[aria-label="Editar Satisfacción"]').trigger('click')
    const form = wrapper.get('[data-testid=kr-form]')
    await form.findAll('input')[2]!.setValue('20')
    await form.trigger('submit')
    await flushPromises()
    const patch = request.mock.calls.find(([, init]) => init.method === 'PATCH')!
    expect(patch[0]).toBe('/api/objectives/o/key-results/k')
    expect(JSON.parse(String(patch[1].body))).toMatchObject({ version: 2, target_value: 20, current_value: 4, calc_mode: 'manual' })
    expect(wrapper.find('[data-testid=kr-form]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('dice enseguida que el objetivo no existe para quien no lo ve', async () => {
    const { wrapper, request } = await render(false, undefined, 404)
    expect(wrapper.find('[role=alert]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('Cargando')
    expect(request).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
})
