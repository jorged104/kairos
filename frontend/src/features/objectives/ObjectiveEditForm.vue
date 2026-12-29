<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { updateObjective, type ObjectiveUpdateInput } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import RichTextEditor from '@/features/richtext/RichTextEditor.vue'
import { usePeople } from '@/features/work/usePeople'
import type { Objective } from '@/types/work'
import { useObjectiveChange } from './useObjectiveChange'

// Title, description, owner and period, saved with the version that was
// opened (spec 025, RF-2; spec 026, RF-26).
const props = defineProps<{ objective: Objective }>()
const emit = defineEmits<{ done: [] }>()
const error = defineModel<unknown>('error')
const { t } = useI18n()
const { users } = usePeople()
// The current owner stays among the options when the directory does not bring them.
const owners = computed(() => {
  const o = props.objective.owner
  return users.value.some((u) => u.id === o.id) ? users.value : [o, ...users.value]
})

const o = props.objective
const draft = ref<ObjectiveUpdateInput>({
  title: o.title, version: o.version, owner_id: o.owner.id, description: o.description,
  period_start: o.period_start, period_end: o.period_end,
})
const save = useObjectiveChange(error)(() => updateObjective(o.id, draft.value), () => emit('done'))
</script>

<template>
  <form class="grid gap-4 rounded-xl border bg-background p-4 sm:grid-cols-3" data-testid="objective-edit" @submit.prevent="save.mutate()">
    <div class="flex flex-col gap-1.5 sm:col-span-3">
      <Label for="e-title">{{ t('objectives.titlePlaceholder') }}</Label>
      <Input id="e-title" v-model="draft.title" maxlength="255" required />
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="e-owner">{{ t('objectives.owner') }}</Label>
      <NativeSelect id="e-owner" v-model="draft.owner_id" required>
        <option v-for="u in owners" :key="u.id" :value="u.id">{{ u.name }}</option>
      </NativeSelect>
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="e-start">{{ t('objectives.periodStart') }}</Label>
      <Input id="e-start" v-model="draft.period_start" type="date" required />
    </div>
    <div class="flex flex-col gap-1.5">
      <Label for="e-end">{{ t('objectives.periodEnd') }}</Label>
      <Input id="e-end" v-model="draft.period_end" type="date" :min="draft.period_start" required />
    </div>
    <div class="flex min-w-0 flex-col gap-1.5 sm:col-span-3">
      <span class="text-sm font-medium">{{ t('objectives.description') }}</span>
      <RichTextEditor v-model="draft.description" />
    </div>
    <div class="flex gap-2 sm:col-span-3">
      <Button type="submit" :disabled="save.isPending.value || !draft.title.trim()">{{ t('common.save') }}</Button>
      <Button type="button" variant="ghost" @click="emit('done')">{{ t('common.cancel') }}</Button>
    </div>
  </form>
</template>
