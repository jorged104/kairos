<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { fetchAuthConfig, register } from '@/api/auth'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useErrorMessage } from '@/composables/useErrorMessage'
import { safeRedirect } from '@/router'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const errorMessage = useErrorMessage()

// With mail, the password is created from the link sent to the address (spec 027, RF-6).
const { data: config } = useQuery({ queryKey: ['auth', 'config'], queryFn: fetchAuthConfig })
const byMail = computed(() => !!config.value?.registration_by_mail)
const sent = ref(false)

const name = ref('')
const email = ref('')
const password = ref('')
const submitting = ref(false)
const error = ref<unknown>(null)

async function submit() {
  submitting.value = true
  error.value = null
  try {
    const res = await register(name.value, email.value, password.value)
    if ('confirm_by_mail' in res) {
      sent.value = true
      return
    }
    auth.set(res)
    await router.push(safeRedirect(route.query.redirect))
  } catch (e) {
    error.value = e
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <main class="mx-auto flex min-h-svh max-w-sm flex-col justify-center p-4">
    <Card>
      <CardHeader>
        <CardTitle>{{ t('auth.register.title') }}</CardTitle>
        <CardDescription>{{ byMail ? t('auth.register.descriptionMail') : t('auth.register.description') }}</CardDescription>
      </CardHeader>
      <CardContent>
        <div v-if="sent" class="flex flex-col gap-3" data-testid="register-sent">
          <Alert role="status"><AlertDescription>{{ t('auth.register.sent', { email }) }}</AlertDescription></Alert>
          <RouterLink :to="{ name: 'login' }" class="text-center text-sm underline">{{ t('accounts.backToLogin') }}</RouterLink>
        </div>
        <form v-else class="flex flex-col gap-3" @submit.prevent="submit">
          <Alert v-if="error" variant="destructive" role="alert">
            <AlertDescription>{{ errorMessage(error) }}</AlertDescription>
          </Alert>
          <div class="flex flex-col gap-1.5">
            <Label for="name">{{ t('auth.fields.name') }}</Label>
            <Input id="name" v-model="name" autocomplete="name" required />
          </div>
          <div class="flex flex-col gap-1.5">
            <Label for="email">{{ t('auth.fields.email') }}</Label>
            <Input id="email" v-model="email" type="email" autocomplete="email" required />
          </div>
          <div v-if="config && !byMail" class="flex flex-col gap-1.5">
            <Label for="password">{{ t('auth.fields.password') }}</Label>
            <Input id="password" v-model="password" type="password" autocomplete="new-password" required />
            <p class="text-xs text-muted-foreground">{{ t('auth.passwordHint') }}</p>
          </div>
          <Button type="submit" :disabled="submitting || !config">{{ t('auth.register.submit') }}</Button>
          <RouterLink :to="{ name: 'login', query: route.query }" class="text-center text-sm underline">
            {{ t('auth.register.backToLogin') }}
          </RouterLink>
        </form>
      </CardContent>
    </Card>
  </main>
</template>
