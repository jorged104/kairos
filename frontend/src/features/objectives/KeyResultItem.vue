<script setup lang="ts">
import { Link2, Pencil, Trash2, X } from '@lucide/vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { deleteKeyResult, getWorkItemByKey, linkKeyResult, unlinkKeyResult, updateKeyResult } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import ProgressBar from '@/features/work/ProgressBar.vue'
import type { KeyResult, Objective } from '@/types/work'
import KeyResultForm from './KeyResultForm.vue'
import { useObjectiveChange } from './useObjectiveChange'

// A key result with its value, its progress and what it is measured by.
const props = defineProps<{ objective: Objective; keyResult: KeyResult }>()
const error = defineModel<unknown>('error')
const { t, locale } = useI18n()
const change = useObjectiveChange(error)
const manage = computed(() => props.objective.can.manage)
const open = ref<'' | 'edit' | 'value' | 'link'>('')
const toggle = (what: 'edit' | 'value' | 'link') => (open.value = open.value === what ? '' : what)
function close() {
  open.value = ''
  error.value = null
}
const num = (n: number) => n.toLocaleString(locale.value, { maximumFractionDigits: 2 })

const current = ref<number | string>('')
function editValue() {
  current.value = props.keyResult.current_value
  toggle('value')
}
const saveValue = change(() => {
  const { version, title, unit, start_value, target_value, calc_mode, position } = props.keyResult
  return updateKeyResult(props.objective.id, props.keyResult.id, {
    version, title, unit, start_value, target_value, calc_mode, position, current_value: Number(current.value),
  })
}, close)

const remove = change(() => deleteKeyResult(props.objective.id, props.keyResult.id))
function askRemove() {
  if (window.confirm(t('objectives.confirmRemoveKr', { title: props.keyResult.title }))) remove.mutate()
}

const wikey = ref('')
const milestone = ref('')
const linkWorkItem = change(
  async () => linkKeyResult(props.objective.id, props.keyResult.id, 'work-items', (await getWorkItemByKey(wikey.value.trim())).id),
  () => (wikey.value = ''),
)
const linkMilestone = change(
  () => linkKeyResult(props.objective.id, props.keyResult.id, 'milestones', milestone.value),
  () => (milestone.value = ''),
)
const unlink = change((l: KeyResult['links'][number]) =>
  unlinkKeyResult(props.objective.id, props.keyResult.id, l.kind === 'work_item' ? 'work-items' : 'milestones', l.id),
)
</script>

<template>
  <li class="flex flex-col gap-3 p-4" data-testid="key-result">
    <div class="flex items-start gap-2">
      <div class="min-w-0 flex-1">
        <h3 class="font-medium break-words">{{ keyResult.title }}</h3>
        <p class="text-sm text-muted-foreground">
          {{ t('objectives.current') }} <span class="font-medium text-foreground tabular-nums">{{ num(keyResult.current_value) }} {{ keyResult.unit }}</span>
          · {{ t('objectives.targetValue') }} {{ num(keyResult.target_value) }} · {{ t('objectives.startValue') }} {{ num(keyResult.start_value) }} ·
          <template v-if="keyResult.calc_mode === 'derivado'">{{ t('objectives.linkedDone', { done: keyResult.linked_done, total: keyResult.linked_total }) }}</template>
          <template v-else>{{ t('objectives.modes.manual') }}</template>
        </p>
      </div>
      <template v-if="manage">
        <Button size="icon-sm" variant="ghost" :aria-label="t('objectives.editKr', { title: keyResult.title })" :title="t('common.edit')" :aria-expanded="open === 'edit'" @click="toggle('edit')">
          <Pencil />
        </Button>
        <Button size="icon-sm" variant="ghost" :aria-label="t('objectives.removeKr', { title: keyResult.title })" :title="t('common.remove')" :disabled="remove.isPending.value" data-testid="kr-remove" @click="askRemove">
          <Trash2 />
        </Button>
      </template>
    </div>

    <ProgressBar :value="keyResult.progress" :label="keyResult.title" />

    <ul v-if="keyResult.links.length" class="flex flex-wrap gap-1.5 text-xs">
      <li v-for="l in keyResult.links" :key="l.id" class="flex max-w-full items-center gap-1 rounded-md bg-muted px-2 py-1">
        <span v-if="l.hidden" class="text-muted-foreground">{{ t('objectives.hiddenLink') }}</span>
        <RouterLink v-else :to="l.kind === 'work_item' ? `/work-items/${l.label}` : `/milestones/${l.id}`" class="truncate hover:underline">
          <span class="font-mono text-muted-foreground">{{ l.kind === 'work_item' ? l.label : `◆ ${l.label}` }}</span> {{ l.name }}
        </RouterLink>
        <button
          v-if="manage"
          type="button"
          class="rounded text-muted-foreground hover:text-foreground"
          :aria-label="t('objectives.unlinkNamed', { name: l.hidden ? t('objectives.hiddenLink') : `${l.label} ${l.name}` })"
          @click="unlink.mutate(l)"
        >
          <X class="size-3.5" />
        </button>
      </li>
    </ul>

    <KeyResultForm v-if="manage && open === 'edit'" v-model:error="error" :objective-id="objective.id" :key-result="keyResult" @done="close" />
    <template v-else-if="manage && keyResult.calc_mode === 'manual'">
      <form v-if="open === 'value'" class="flex flex-wrap items-center gap-2" data-testid="kr-value" @submit.prevent="saveValue.mutate()">
        <Input v-model="current" type="number" step="any" class="w-32" :aria-label="t('objectives.current')" required />
        <span v-if="keyResult.unit" class="text-sm text-muted-foreground">{{ keyResult.unit }}</span>
        <Button type="submit" size="sm" :disabled="saveValue.isPending.value">{{ t('common.save') }}</Button>
        <Button type="button" size="sm" variant="ghost" @click="close">{{ t('common.cancel') }}</Button>
      </form>
      <Button v-else size="sm" variant="outline" class="self-start" @click="editValue">{{ t('objectives.updateCurrent') }}</Button>
    </template>
    <template v-else-if="manage">
      <div v-if="open === 'link'" class="flex flex-col gap-2 rounded-lg bg-muted/40 p-3 text-sm">
        <form class="flex gap-2" @submit.prevent="linkWorkItem.mutate()">
          <Input v-model="wikey" class="min-w-0 flex-1 bg-background" :placeholder="t('milestones.linkPlaceholder')" :aria-label="t('objectives.linkWorkItem')" required />
          <Button type="submit" size="sm" variant="outline" class="h-8" :disabled="linkWorkItem.isPending.value">{{ t('objectives.linkWorkItem') }}</Button>
        </form>
        <form v-if="objective.milestones.length" class="flex gap-2" @submit.prevent="linkMilestone.mutate()">
          <NativeSelect v-model="milestone" class="flex-1 bg-background" :aria-label="t('objectives.linkMilestone')" required>
            <option value="" disabled>{{ t('objectives.chooseMilestone') }}</option>
            <option v-for="m in objective.milestones" :key="m.id" :value="m.id">{{ m.project.identifier }} · {{ m.name }}</option>
          </NativeSelect>
          <Button type="submit" size="sm" variant="outline" class="h-8" :disabled="linkMilestone.isPending.value">{{ t('objectives.linkMilestone') }}</Button>
        </form>
        <Button size="sm" variant="ghost" class="self-start" @click="close">{{ t('common.close') }}</Button>
      </div>
      <Button v-else size="sm" variant="outline" class="self-start" @click="toggle('link')"><Link2 aria-hidden="true" />{{ t('objectives.linkEvidence') }}</Button>
    </template>
  </li>
</template>
