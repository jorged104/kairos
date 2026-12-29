<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { Plus, X } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { linkObjective, listMilestones, unlinkObjective } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { milestoneVariant } from '@/features/work/Badges'
import type { Objective } from '@/types/work'
import { objectiveProjects } from './objectiveProjects'
import { formatDay } from './pace'
import { useObjectiveChange } from './useObjectiveChange'

// Milestones contributing to the objective (spec 004, RF-105, RF-115).
const props = defineProps<{ objective: Objective }>()
const error = defineModel<unknown>('error')
const { t, locale } = useI18n()
const change = useObjectiveChange(error)
const manage = computed(() => props.objective.can.manage)
const adding = ref(false)
const project = ref('')
const milestone = ref('')
watch(project, () => (milestone.value = ''))
const { data: projects } = useQuery({
  queryKey: ['projects', 'for-objectives'],
  queryFn: objectiveProjects,
  enabled: computed(() => manage.value && adding.value),
})
const { data: milestones } = useQuery({
  queryKey: computed(() => ['milestones', project.value]),
  queryFn: () => listMilestones(project.value),
  enabled: computed(() => !!project.value),
})
const options = computed(() => (project.value ? (milestones.value ?? []) : []).filter((m) => !props.objective.milestones.some((x) => x.id === m.id)))
const link = change(() => linkObjective(props.objective.id, 'milestones', milestone.value), () => (milestone.value = ''))
const unlink = change((id: string) => unlinkObjective(props.objective.id, 'milestones', id))
</script>

<template>
  <section class="rounded-xl border bg-background" :aria-label="t('objectives.milestones')">
    <div class="flex min-h-13 flex-wrap items-center justify-between gap-2 border-b px-4 py-3">
      <h2 class="font-medium">{{ t('objectives.milestones') }}</h2>
      <Button v-if="manage" size="sm" variant="outline" :aria-label="t('objectives.linkMilestone')" :aria-expanded="adding" @click="adding = !adding">
        <Plus aria-hidden="true" />{{ t('common.add') }}
      </Button>
    </div>
    <form v-if="manage && adding" class="flex flex-col gap-2 border-b bg-muted/40 px-4 py-3 text-sm" @submit.prevent="link.mutate()">
      <NativeSelect v-model="project" class="bg-background" :aria-label="t('objectives.project')">
        <option value="">{{ t('objectives.chooseProject') }}</option>
        <option v-for="p in projects ?? []" :key="p.id" :value="p.id">{{ p.identifier }} · {{ p.name }}</option>
      </NativeSelect>
      <NativeSelect v-model="milestone" class="bg-background" :aria-label="t('objectives.chooseMilestone')" :disabled="!project" required>
        <option value="" disabled>{{ t('objectives.chooseMilestone') }}</option>
        <option v-for="m in options" :key="m.id" :value="m.id">{{ m.name }}</option>
      </NativeSelect>
      <Button type="submit" size="sm" class="self-start" :disabled="!milestone || link.isPending.value">{{ t('objectives.linkProject') }}</Button>
    </form>
    <ul class="divide-y text-sm">
      <li v-for="m in objective.milestones" :key="m.id" class="flex min-h-11 items-center gap-2 px-4 py-2" data-testid="objective-milestone">
        <span class="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
          <RouterLink :to="`/milestones/${m.id}`" class="hover:underline"><span class="font-mono text-xs text-muted-foreground">{{ m.project.identifier }}</span> {{ m.name }}</RouterLink>
          <Badge :variant="milestoneVariant[m.status]">{{ t(`milestones.statuses.${m.status}`) }}</Badge>
          <span class="text-xs text-muted-foreground">{{ (m.completed_on ?? m.due_date) ? formatDay((m.completed_on ?? m.due_date)!, locale) : '' }}</span>
        </span>
        <Button v-if="manage" size="icon-sm" variant="ghost" :title="t('common.remove')" :aria-label="t('objectives.unlinkNamed', { name: m.name })" @click="unlink.mutate(m.id)"><X /></Button>
      </li>
      <li v-if="!objective.milestones.length" class="px-4 py-3 text-muted-foreground">{{ objective.hidden_projects ? t('objectives.noVisibleMilestones') : t('objectives.noMilestones') }}</li>
    </ul>
  </section>
</template>
