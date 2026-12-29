<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// Key results met out of the total, as segments and in words.
const props = defineProps<{ done: number; total: number }>()
const { t } = useI18n()
const label = computed(() => (props.total ? t('objectives.krDone', { done: props.done, total: props.total }, props.total) : t('objectives.noKr')))
</script>

<template>
  <span class="flex min-w-0 items-center gap-2" data-testid="objective-krs">
    <span v-if="total && total <= 10" class="flex shrink-0 gap-0.5" aria-hidden="true">
      <span v-for="n in total" :key="n" class="h-1.5 w-3.5 rounded-full" :class="n <= done ? 'bg-green-600 dark:bg-green-500' : 'bg-foreground/15'" />
    </span>
    {{ label }}
  </span>
</template>
