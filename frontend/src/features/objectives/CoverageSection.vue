<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { Plus, X } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { linkObjective, unlinkObjective } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useErrorMessage } from '@/composables/useErrorMessage'
import type { Objective } from '@/types/work'
import { linkOptions, objectiveProjects } from './objectiveProjects'
import { useObjectiveChange } from './useObjectiveChange'

// Programs and projects covered by the objective (spec 025, RF-2 to RF-5).
const props = defineProps<{ objective: Objective }>()
const error = defineModel<unknown>('error')
const { t } = useI18n()
const errorMessage = useErrorMessage()
const change = useObjectiveChange(error)
const manage = computed(() => props.objective.can.manage)
const adding = ref(false)
const { data: projects, error: projectsError } = useQuery({
  queryKey: ['projects', 'for-objectives'],
  queryFn: objectiveProjects,
  enabled: computed(() => manage.value && adding.value),
})
const search = ref('')
const chosen = ref('')
watch(search, () => (chosen.value = ''))
const options = computed(() => linkOptions(projects.value ?? [], props.objective.projects, search.value))
const link = change(() => linkObjective(props.objective.id, 'projects', chosen.value), () => (chosen.value = ''))
const unlink = change((id: string) => unlinkObjective(props.objective.id, 'projects', id))
</script>

<template>
  <section class="rounded-xl border bg-background" :aria-label="t('objectives.coverage')">
    <div class="flex min-h-13 flex-wrap items-center justify-between gap-2 border-b px-4 py-3">
      <h2 class="font-medium">{{ t('objectives.coverage') }}</h2>
      <Button v-if="manage" size="sm" variant="outline" :aria-label="t('objectives.linkCoverage')" :aria-expanded="adding" data-testid="coverage-add" @click="adding = !adding">
        <Plus aria-hidden="true" />{{ t('common.add') }}
      </Button>
    </div>
    <div v-if="manage && adding" class="flex flex-col gap-2 border-b bg-muted/40 px-4 py-3 text-sm">
      <p class="text-muted-foreground">{{ t('objectives.coverageHint') }}</p>
      <Alert v-if="projectsError" variant="destructive" role="alert">
        <AlertDescription>{{ errorMessage(projectsError) }}</AlertDescription>
      </Alert>
      <form class="flex flex-col gap-2" data-testid="coverage-form" @submit.prevent="link.mutate()">
        <Input v-model="search" type="search" class="bg-background" :placeholder="t('objectives.findProject')" :aria-label="t('objectives.findProject')" />
        <NativeSelect v-model="chosen" class="bg-background" :aria-label="t('objectives.chooseLink')" required>
          <option value="" disabled>{{ t('objectives.chooseLink') }}</option>
          <option v-for="p in options" :key="p.id" :value="p.id">
            {{ t(p.is_program ? 'objectives.program' : 'objectives.project') }} · {{ p.identifier }} · {{ p.name }}
          </option>
        </NativeSelect>
        <Button type="submit" size="sm" class="self-start" :disabled="!chosen || link.isPending.value">{{ t('objectives.linkProject') }}</Button>
      </form>
      <p v-if="projects && !options.length" class="text-muted-foreground">{{ t('objectives.noMatches') }}</p>
    </div>
    <ul class="divide-y text-sm">
      <li v-for="p in objective.projects" :key="p.id" class="flex min-h-11 items-center gap-2 px-4 py-2" data-testid="objective-project">
        <span class="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
          <RouterLink :to="`/projects/${p.id}`" class="hover:underline"><span class="font-mono text-xs text-muted-foreground">{{ p.identifier }}</span> {{ p.name }}</RouterLink>
          <Badge v-if="p.is_program" variant="outline">{{ t('objectives.program') }}</Badge>
          <span class="text-xs text-muted-foreground">
            {{ [p.inherited ? '' : t('objectives.direct'), p.inherited || p.program_keys?.length ? `${t('objectives.inherited')} ${p.program_keys?.join(', ') ?? ''}`.trim() : ''].filter(Boolean).join(' · ') }}
          </span>
        </span>
        <Button v-if="manage && !p.inherited" size="icon-sm" variant="ghost" :title="t('common.remove')" :aria-label="t('objectives.unlinkNamed', { name: p.identifier })" @click="unlink.mutate(p.id)"><X /></Button>
      </li>
      <li v-if="objective.hidden_projects" class="px-4 py-3 text-muted-foreground" data-testid="objective-hidden">
        {{ t('objectives.hiddenProjects', { count: objective.hidden_projects }, objective.hidden_projects) }}
      </li>
      <li v-if="!objective.projects.length && !objective.hidden_projects" class="px-4 py-3 text-muted-foreground">{{ t('objectives.noProjects') }}</li>
    </ul>
  </section>
</template>
