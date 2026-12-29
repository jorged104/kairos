<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { pace, tone, TONES } from './pace'

// The pace in words, for an active objective (spec 026, RF-21, RF-22).
const props = defineProps<{ objective: Parameters<typeof pace>[0]; stacked?: boolean }>()
const { t } = useI18n()
const now = computed(() => pace(props.objective))
</script>

<template>
  <p v-if="now" class="flex text-sm" :class="stacked ? 'flex-col items-center' : 'flex-wrap gap-x-2'">
    <span class="font-medium" :class="TONES[tone(objective)].text" data-testid="pace-state">{{
      now.behind ? t('objectives.pace.behind', { count: now.behind }, now.behind) : t('objectives.pace.onPace')
    }}</span>
    <span class="whitespace-nowrap text-muted-foreground">{{ t('objectives.pace.elapsed', { percent: now.elapsed }) }}</span>
  </p>
</template>
