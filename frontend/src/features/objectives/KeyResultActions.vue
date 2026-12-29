<script setup lang="ts">
import { Pencil, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'

defineProps<{ title: string; editing: boolean; disabled: boolean }>()
const emit = defineEmits<{ edit: []; remove: [] }>()
const { t } = useI18n()
</script>

<template>
  <Button size="icon-sm" variant="ghost" class="text-muted-foreground" :aria-label="t('objectives.editKr', { title })" :title="t('common.edit')" :aria-expanded="editing" @click="emit('edit')"><Pencil /></Button>
  <Button size="icon-sm" variant="ghost" class="text-muted-foreground" :aria-label="t('objectives.removeKr', { title })" :title="t('common.remove')" :disabled="disabled" data-testid="kr-remove" @click="emit('remove')"><Trash2 /></Button>
</template>
