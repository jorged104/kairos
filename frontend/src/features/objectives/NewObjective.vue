<script setup lang="ts">
import { useMutation, useQuery } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { createObjective } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useErrorMessage } from '@/composables/useErrorMessage'
import { usePeople } from '@/features/work/usePeople'
import { useAuthStore } from '@/stores/auth'
import { OBJECTIVE_SCOPES, type Objective, type ObjectiveScope } from '@/types/work'
import { objectiveProjects } from './objectiveProjects'

// A new objective in draft (spec 004, RF-97, RF-98; spec 026, RF-19).
const emit = defineEmits<{ created: [Objective]; cancel: [] }>()
const { t } = useI18n()
const auth = useAuthStore()
const errorMessage = useErrorMessage()
const { users, ownTeams } = usePeople()

// Organization objectives only for administrators.
const scopes = computed(() => OBJECTIVE_SCOPES.filter((s) => s !== 'organizacion' || auth.can('objectives:create:all')))
const form = ref({ title: '', scope: 'equipo' as ObjectiveScope, teamId: '', projectId: '', ownerId: '', start: '', end: '' })
const { data: projects, error: projectsError } = useQuery({
  queryKey: ['projects', 'for-objectives'],
  queryFn: objectiveProjects,
  enabled: computed(() => form.value.scope === 'proyecto'),
})
const create = useMutation({
  mutationFn: () => {
    const f = form.value
    return createObjective({
      title: f.title,
      scope: f.scope,
      scope_team_id: f.scope === 'equipo' ? f.teamId : undefined,
      scope_project_id: f.scope === 'proyecto' ? f.projectId : undefined,
      owner_id: f.ownerId || undefined,
      period_start: f.start,
      period_end: f.end,
    })
  },
  onSuccess: (o) => emit('created', o),
})
const error = computed(() => create.error.value ?? projectsError.value)
</script>

<template>
  <form class="grid gap-4 rounded-xl border bg-background p-4 sm:grid-cols-2 lg:grid-cols-3" data-testid="objective-new-form" @submit.prevent="create.mutate()">
    <h2 class="text-base font-semibold sm:col-span-2 lg:col-span-3">{{ t('objectives.new') }}</h2>
    <Alert v-if="error" variant="destructive" role="alert" class="sm:col-span-2 lg:col-span-3">
      <AlertDescription>{{ errorMessage(error) }}</AlertDescription>
    </Alert>
    <div class="flex flex-col gap-1.5 sm:col-span-2 lg:col-span-3">
      <Label for="o-title">{{ t('objectives.titlePlaceholder') }}</Label>
      <Input id="o-title" v-model="form.title" maxlength="255" required autofocus />
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="o-scope">{{ t('objectives.scope') }}</Label>
      <NativeSelect id="o-scope" v-model="form.scope">
        <option v-for="s in scopes" :key="s" :value="s">{{ t(`objectives.scopes.${s}`) }}</option>
      </NativeSelect>
    </div>
    <div v-if="form.scope === 'equipo'" class="flex flex-col gap-1.5">
      <Label for="o-team">{{ t('objectives.team') }}</Label>
      <NativeSelect id="o-team" v-model="form.teamId" required>
        <option value="" disabled>{{ t('projects.chooseTeam') }}</option>
        <option v-for="{ team, depth } in ownTeams" :key="team.id" :value="team.id">{{ '  '.repeat(depth) + team.name }}</option>
      </NativeSelect>
    </div>
    <div v-else-if="form.scope === 'proyecto'" class="flex flex-col gap-1.5">
      <Label for="o-project">{{ t('objectives.project') }}</Label>
      <NativeSelect id="o-project" v-model="form.projectId" required>
        <option value="" disabled>{{ t('objectives.chooseProject') }}</option>
        <option v-for="p in projects ?? []" :key="p.id" :value="p.id">{{ p.is_program ? t('objectives.program') + ' · ' : '' }}{{ p.identifier }} · {{ p.name }}</option>
      </NativeSelect>
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="o-owner">{{ t('objectives.owner') }}</Label>
      <NativeSelect id="o-owner" v-model="form.ownerId">
        <option value="">{{ t('objectives.ownerMe') }}</option>
        <option v-for="u in users.filter((u) => u.id !== auth.me?.id)" :key="u.id" :value="u.id">{{ u.name }}</option>
      </NativeSelect>
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="o-start">{{ t('objectives.periodStart') }}</Label>
      <Input id="o-start" v-model="form.start" type="date" required />
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="o-end">{{ t('objectives.periodEnd') }}</Label>
      <Input id="o-end" v-model="form.end" type="date" :min="form.start" required />
    </div>
    <div class="flex gap-2 sm:col-span-2 lg:col-span-3">
      <Button type="submit" :disabled="create.isPending.value || !form.title.trim()">{{ t('common.create') }}</Button>
      <Button type="button" variant="ghost" @click="emit('cancel')">{{ t('common.cancel') }}</Button>
    </div>
  </form>
</template>
