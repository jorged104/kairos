<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import AvatarStack from '@/features/work/AvatarStack.vue'
import type { ObjectiveSummary } from '@/types/work'
import KeyResultPips from './KeyResultPips.vue'
import { formatPeriod } from './pace'
import PaceDial from './PaceDial.vue'
import PaceState from './PaceState.vue'

// An objective in the list: a card while it is active, a compact row otherwise
// (spec 026, RF-15). The whole of it opens the objective.
const props = defineProps<{ objective: ObjectiveSummary }>()
const { t, locale } = useI18n()
const place = computed(() =>
  [t(`objectives.scopes.${props.objective.scope}`), props.objective.scope_team?.name || props.objective.scope_project?.name].filter(Boolean).join(' · '),
)
const link =
  'rounded-sm font-medium break-words outline-none after:absolute after:inset-0 after:rounded-xl focus-visible:after:ring-3 focus-visible:after:ring-ring/50'
</script>

<template>
  <li
    v-if="objective.status === 'activo'"
    class="relative flex flex-col rounded-xl border bg-background transition-[border-color,box-shadow] hover:border-foreground/25 hover:shadow-sm"
    data-testid="objective-row"
  >
    <div class="flex flex-1 items-center gap-5 p-5">
      <PaceDial :objective="objective" />
      <div class="flex min-w-0 flex-col gap-1.5">
        <p class="text-xs text-muted-foreground">{{ place }} · {{ formatPeriod(objective.period_start, objective.period_end, locale) }}</p>
        <h3 class="text-base leading-snug text-balance"><RouterLink :to="`/objectives/${objective.id}`" :class="link">{{ objective.title }}</RouterLink></h3>
        <PaceState :objective="objective" />
      </div>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-t px-5 py-3 text-xs text-muted-foreground">
      <AvatarStack :people="[objective.owner]" />
      <KeyResultPips :done="objective.key_results_done" :total="objective.key_results_total" />
    </div>
  </li>
  <li v-else class="relative flex items-center gap-4 px-4 py-3 transition-colors hover:bg-muted/40" data-testid="objective-row">
    <PaceDial :objective="objective" size="sm" />
    <div class="grid min-w-0 flex-1 items-center gap-x-6 gap-y-1 text-xs text-muted-foreground md:grid-cols-[minmax(0,1fr)_13rem_11rem]">
      <div class="min-w-0">
        <h3 class="text-sm text-foreground"><RouterLink :to="`/objectives/${objective.id}`" :class="link">{{ objective.title }}</RouterLink></h3>
        <p>{{ place }} · {{ formatPeriod(objective.period_start, objective.period_end, locale) }}</p>
      </div>
      <KeyResultPips :done="objective.key_results_done" :total="objective.key_results_total" />
      <AvatarStack :people="[objective.owner]" />
    </div>
  </li>
</template>
