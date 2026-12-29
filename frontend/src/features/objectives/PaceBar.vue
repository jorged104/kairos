<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ObjectiveStatus } from '@/types/work'
import { pace } from './pace'

// Progress of an objective and, while it is active, how much of its period
// has gone by as a mark on the bar (spec 026, RF-21, RF-22).
const props = defineProps<{ objective: { status: ObjectiveStatus; progress: number; period_start: string; period_end: string }; large?: boolean }>()
const { t } = useI18n()
const now = computed(() => pace(props.objective))
</script>

<template>
  <div class="flex flex-col gap-1.5" data-testid="pace">
    <div class="flex flex-wrap items-baseline justify-between gap-x-3">
      <span class="font-semibold tabular-nums" :class="large ? 'text-4xl' : 'text-lg'">{{ objective.progress }} %</span>
      <span v-if="now" class="text-xs font-medium" :class="now.behind ? 'text-amber-700 dark:text-amber-300' : 'text-green-700 dark:text-green-300'" data-testid="pace-state">
        {{ now.behind ? t('objectives.pace.behind', { count: now.behind }, now.behind) : t('objectives.pace.onPace') }}
      </span>
    </div>
    <div class="relative py-0.5">
      <div
        class="h-2 overflow-hidden rounded-full bg-muted"
        role="progressbar"
        :aria-valuenow="objective.progress"
        aria-valuemin="0"
        aria-valuemax="100"
        :aria-label="t('objectives.progress')"
      >
        <div class="h-full rounded-full bg-primary transition-all" :style="{ width: `${objective.progress}%` }" />
      </div>
      <span
        v-if="now"
        class="absolute inset-y-0 w-0.5 -translate-x-1/2 rounded-full bg-foreground ring-2 ring-background"
        :style="{ left: `${now.elapsed}%` }"
        aria-hidden="true"
      />
    </div>
    <span v-if="now" class="text-xs text-muted-foreground">{{ t('objectives.pace.elapsed', { percent: now.elapsed }) }}</span>
  </div>
</template>
