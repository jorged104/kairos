<script setup lang="ts">
import { ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { createKeyResult, updateKeyResult, type KeyResultInput } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { KeyResult } from '@/types/work'
import { useObjectiveChange } from './useObjectiveChange'

// A new key result, or the definition of one that exists (spec 026, RF-26).
const props = defineProps<{ objectiveId: string; keyResult?: KeyResult }>()
const emit = defineEmits<{ done: [] }>()
const error = defineModel<unknown>('error')
const { t } = useI18n()
const id = useId()

const k = props.keyResult
const form = ref<KeyResultInput>({
  title: k?.title ?? '', unit: k?.unit ?? '', start_value: k?.start_value ?? 0, target_value: k?.target_value ?? 100, calc_mode: k?.calc_mode ?? 'derivado',
})
const save = useObjectiveChange(error)(
  () => {
    const input = { ...form.value, start_value: Number(form.value.start_value), target_value: Number(form.value.target_value) }
    if (!k) return createKeyResult(props.objectiveId, input)
    // A derived value is worked out by the API, which rejects one sent by hand.
    const current = input.calc_mode === 'manual' ? k.current_value : undefined
    return updateKeyResult(props.objectiveId, k.id, { ...input, version: k.version, position: k.position, current_value: current })
  },
  () => emit('done'),
)
</script>

<template>
  <form class="grid grid-cols-2 gap-3 rounded-lg bg-muted/40 p-3 sm:grid-cols-4" data-testid="kr-form" @submit.prevent="save.mutate()">
    <div class="col-span-2 flex flex-col gap-1.5 sm:col-span-4">
      <Label :for="`${id}-title`">{{ t('objectives.krTitle') }}</Label>
      <Input :id="`${id}-title`" v-model="form.title" maxlength="255" required />
    </div>
    <div class="flex min-w-0 flex-col gap-1.5">
      <Label :for="`${id}-start`">{{ t('objectives.startValue') }}</Label>
      <Input :id="`${id}-start`" v-model="form.start_value" type="number" step="any" required />
    </div>
    <div class="flex min-w-0 flex-col gap-1.5">
      <Label :for="`${id}-target`">{{ t('objectives.targetValue') }}</Label>
      <Input :id="`${id}-target`" v-model="form.target_value" type="number" step="any" required />
    </div>
    <div class="flex min-w-0 flex-col gap-1.5">
      <Label :for="`${id}-unit`">{{ t('objectives.unit') }}</Label>
      <Input :id="`${id}-unit`" v-model="form.unit" />
    </div>
    <div class="flex min-w-0 flex-col gap-1.5">
      <Label :for="`${id}-mode`">{{ t('objectives.mode') }}</Label>
      <NativeSelect :id="`${id}-mode`" v-model="form.calc_mode">
        <option value="derivado">{{ t('objectives.modes.derivado') }}</option>
        <option value="manual">{{ t('objectives.modes.manual') }}</option>
      </NativeSelect>
    </div>
    <div class="col-span-2 flex gap-2 sm:col-span-4">
      <Button type="submit" size="sm" :disabled="save.isPending.value || !form.title.trim()">{{ k ? t('common.save') : t('common.add') }}</Button>
      <Button type="button" size="sm" variant="ghost" @click="emit('done')">{{ t('common.cancel') }}</Button>
    </div>
  </form>
</template>
