<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { pace, tone, TONES } from './pace'

// The objective as a clock: the arc is what has been achieved and the hand,
// how much of the period has gone by (spec 026, RF-21).
const props = defineProps<{ objective: Parameters<typeof pace>[0]; size?: 'sm' | 'md' | 'lg' }>()
const { t } = useI18n()
const now = computed(() => pace(props.objective))
const colors = computed(() => TONES[tone(props.objective)])
const SIZES = { sm: 'size-12 text-xs', md: 'size-22 text-lg', lg: 'size-36 text-4xl' }
</script>

<template>
  <div
    class="relative grid shrink-0 place-items-center"
    :class="SIZES[size ?? 'md']"
    role="progressbar"
    :aria-valuenow="objective.progress"
    aria-valuemin="0"
    aria-valuemax="100"
    :aria-label="t('objectives.progress')"
  >
    <svg viewBox="0 0 100 100" class="absolute inset-0 size-full -rotate-90 fill-none" aria-hidden="true">
      <circle cx="50" cy="50" r="42" stroke-width="9" class="stroke-foreground/10" />
      <circle
        v-if="objective.progress"
        cx="50"
        cy="50"
        r="42"
        stroke-width="9"
        stroke-linecap="round"
        pathLength="100"
        :stroke-dasharray="`${objective.progress} 100`"
        class="transition-all duration-500 motion-reduce:transition-none"
        :class="colors.stroke"
      />
      <g v-if="now" :transform="`rotate(${now.elapsed * 3.6} 50 50)`">
        <!-- Kept apart from the arc; the large one sits on a tinted ground. -->
        <line v-if="size !== 'lg'" x1="83" y1="50" x2="99" y2="50" stroke-width="8" stroke-linecap="round" class="stroke-background" />
        <line x1="84" y1="50" x2="98" y2="50" stroke-width="3.5" stroke-linecap="round" class="stroke-foreground" />
      </g>
    </svg>
    <span class="font-semibold tracking-tight tabular-nums">{{ objective.progress }}<span v-if="size !== 'sm'" class="text-[0.6em] font-medium text-muted-foreground">%</span></span>
  </div>
</template>
