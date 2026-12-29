<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { Badge } from '@/components/ui/badge'
import AvatarStack from '@/features/work/AvatarStack.vue'
import { objectiveVariant } from '@/features/work/Badges'
import type { ObjectiveSummary } from '@/types/work'
import { formatPeriod } from './pace'
import PaceBar from './PaceBar.vue'

// An objective in the list (spec 026, RF-15).
const props = defineProps<{ objective: ObjectiveSummary }>()
const { t, locale } = useI18n()
const place = computed(() => props.objective.scope_team?.name || props.objective.scope_project?.name)
</script>

<template>
  <li class="relative grid gap-x-8 gap-y-3 p-4 transition-colors hover:bg-muted/40 md:grid-cols-[minmax(0,1fr)_15rem]" data-testid="objective-row">
    <div class="flex min-w-0 flex-col gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <!-- The whole row opens the objective. -->
        <RouterLink
          :to="`/objectives/${objective.id}`"
          class="min-w-0 rounded-sm font-medium break-words outline-none after:absolute after:inset-0 hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          {{ objective.title }}
        </RouterLink>
        <Badge :variant="objectiveVariant[objective.status]">{{ t(`objectives.statuses.${objective.status}`) }}</Badge>
      </div>
      <p class="text-sm text-muted-foreground">
        {{ t(`objectives.scopes.${objective.scope}`) }}<template v-if="place"> · {{ place }}</template>
        · {{ formatPeriod(objective.period_start, objective.period_end, locale) }}
      </p>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
        <AvatarStack :people="[objective.owner]" />
        <span data-testid="objective-krs">
          {{
            objective.key_results_total
              ? t('objectives.krDone', { done: objective.key_results_done, total: objective.key_results_total }, objective.key_results_total)
              : t('objectives.noKr')
          }}
        </span>
      </div>
    </div>
    <PaceBar :objective="objective" class="md:self-center" />
  </li>
</template>
