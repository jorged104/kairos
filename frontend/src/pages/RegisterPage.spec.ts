import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createAppI18n } from '@/lib/i18n'
import RegisterPage from './RegisterPage.vue'

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status })

async function render(byMail: boolean, answer: Response) {
  const config = { local_enabled: true, oidc_enabled: false, registration_enabled: true, registration_by_mail: byMail }
  vi.stubGlobal('fetch', vi.fn((url: string) => Promise.resolve(url === '/api/auth/config' ? json(200, config) : answer)))
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/login', name: 'login', component: { template: '<div />' } },
      { path: '/register', name: 'register', component: RegisterPage },
      { path: '/:p(.*)*', component: { template: '<div />' } },
    ],
  })
  await router.push('/register')
  const wrapper = mount(RegisterPage, {
    global: { plugins: [router, createPinia(), createAppI18n(), [VueQueryPlugin, { queryClient: new QueryClient() }]] },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('RegisterPage', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('con correo no pide contraseña y manda a mirar el buzón (spec 027, RF-6)', async () => {
    const { wrapper, router } = await render(true, json(202, { confirm_by_mail: true }))
    expect(wrapper.find('#password').exists()).toBe(false)
    await wrapper.find('#name').setValue('Ana')
    await wrapper.find('#email').setValue('ana@x.com')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('[data-testid=register-sent]').text()).toContain('ana@x.com')
    expect(router.currentRoute.value.path).toBe('/register')
  })

  it('sin correo pide la contraseña y traduce los errores (spec 027, RF-8, RF-9)', async () => {
    const { wrapper } = await render(false, json(403, { error: { code: 'bootstrap_email_reserved', message: 'x' } }))
    expect(wrapper.find('#password').exists()).toBe(true)
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('se crea desde el servidor')
  })
})
