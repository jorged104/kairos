<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { ArrowLeft, Pencil, Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'
import { ApiError } from '@/api/client'
import { changeObjectiveStatus, getObjective, type ObjectiveAction } from '@/api/work'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useErrorMessage } from '@/composables/useErrorMessage'
import CoverageSection from '@/features/objectives/CoverageSection.vue'
import KeyResultForm from '@/features/objectives/KeyResultForm.vue'
import KeyResultItem from '@/features/objectives/KeyResultItem.vue'
import KeyResultPips from '@/features/objectives/KeyResultPips.vue'
import MilestonesSection from '@/features/objectives/MilestonesSection.vue'
import ObjectiveEditForm from '@/features/objectives/ObjectiveEditForm.vue'
import ObserversCard from '@/features/objectives/ObserversCard.vue'
import { formatPeriod, tone, TONES } from '@/features/objectives/pace'
import PaceDial from '@/features/objectives/PaceDial.vue'
import PaceState from '@/features/objectives/PaceState.vue'
import { useObjectiveChange } from '@/features/objectives/useObjectiveChange'
import RichTextView from '@/features/richtext/RichTextView.vue'
import AvatarStack from '@/features/work/AvatarStack.vue'
import { objectiveVariant } from '@/features/work/Badges'
import { useAuthStore } from '@/stores/auth'

// One objective: first what it says, and each form only when asked for
// (spec 004, RF-97 to RF-115; spec 026, RF-24 to RF-27).
const props = defineProps<{ id: string }>()
const { t, locale } = useI18n()
const qc = useQueryClient()
const errorMessage = useErrorMessage()
const auth = useAuthStore()

const key = computed(() => ['objective', props.id, auth.me?.id])
const { data: objective, error: loadError, isFetchedAfterMount } = useQuery({
  queryKey: key,
  queryFn: () => getObjective(props.id),
  // An objective the user does not see answers 404: say it at once.
  retry: (n, e) => n < 3 && !(e instanceof ApiError && e.status < 500),
})
const manage = computed(() => !!objective.value?.can.manage)

const error = ref<unknown>(null)
const conflict = computed(() => error.value instanceof ApiError && error.value.code === 'version_conflict')
const editing = ref(false)
const addingKr = ref(false)
function reset() {
  error.value = null
  editing.value = false
  addingKr.value = false
}
// Remount child editors only on explicit reload, preserving drafts during refetches.
const editorReset = ref(0)
function reload() {
  editorReset.value++
  reset()
  return qc.invalidateQueries({ queryKey: key.value })
}
watch(() => props.id, reset)

const status = useObjectiveChange(error)((action: ObjectiveAction) => changeObjectiveStatus(props.id, action, objective.value!.version), reset)
const actions = computed((): ObjectiveAction[] => {
  switch (objective.value?.status) {
    case 'borrador':
      return ['activate', 'cancel']
    case 'activo':
      return ['close', 'cancel']
    default:
      return ['reopen']
  }
})
const krDone = computed(() => objective.value?.key_results.filter((k) => k.progress === 100).length ?? 0)
</script>

<template>
  <div class="flex flex-col gap-5">
    <RouterLink v-if="auth.me?.sees_objectives" to="/objectives" class="flex items-center gap-1.5 self-start text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeft class="size-4" aria-hidden="true" />{{ t('objectives.backToList') }}
    </RouterLink>
    <Alert v-if="loadError" variant="destructive" role="alert">
      <AlertDescription>{{ errorMessage(loadError) }}</AlertDescription>
    </Alert>
    <template v-if="objective && isFetchedAfterMount && !loadError">
      <!-- What it is and how it goes, before anything else. -->
      <header class="overflow-hidden rounded-2xl border bg-background" data-testid="objective-hero">
        <div class="grid md:grid-cols-[17rem_minmax(0,1fr)]">
          <div class="flex flex-col items-center justify-center gap-4 p-6 text-center" :class="TONES[tone(objective)].soft">
            <PaceDial :objective="objective" size="lg" />
            <PaceState :objective="objective" stacked />
          </div>
          <div class="flex min-w-0 flex-col gap-4 p-6">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <Badge :variant="objectiveVariant[objective.status]">{{ t(`objectives.statuses.${objective.status}`) }}</Badge>
              <div v-if="objective.can.status && !editing" class="flex flex-wrap gap-1">
                <Button v-if="manage" size="sm" variant="outline" data-testid="objective-edit-open" @click="editing = true"><Pencil aria-hidden="true" />{{ t('objectives.edit') }}</Button>
                <Button
                  v-for="a in actions"
                  :key="a"
                  size="sm"
                  :variant="a === 'cancel' ? 'ghost' : a === 'activate' ? 'default' : 'outline'"
                  :disabled="status.isPending.value || (a === 'activate' && !objective.key_results.length)"
                  @click="status.mutate(a)"
                >
                  {{ t(`objectives.actions.${a}`) }}
                </Button>
              </div>
            </div>
            <h1 class="font-heading text-2xl leading-tight font-semibold tracking-tight text-balance break-words sm:text-3xl">{{ objective.title }}</h1>
            <RichTextView v-if="!editing" :doc="objective.description" class="max-w-prose text-muted-foreground" />
            <dl class="mt-auto flex flex-wrap gap-x-10 gap-y-3 border-t pt-4 text-sm">
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('objectives.owner') }}</dt>
                <dd class="mt-1 flex h-6 items-center"><AvatarStack :people="[objective.owner]" /></dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('objectives.period') }}</dt>
                <dd class="mt-1 flex h-6 items-center">{{ formatPeriod(objective.period_start, objective.period_end, locale) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-muted-foreground">{{ t('objectives.scope') }}</dt>
                <dd class="mt-1 flex min-h-6 items-center">
                  {{ [t(`objectives.scopes.${objective.scope}`), objective.scope_team?.name || objective.scope_project?.name].filter(Boolean).join(' · ') }}
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </header>

      <Alert v-if="error" variant="destructive" role="alert">
        <AlertDescription class="flex flex-wrap items-center gap-2">
          {{ errorMessage(error) }}
          <Button v-if="conflict" size="sm" variant="outline" @click="reload">{{ t('work.reload') }}</Button>
        </AlertDescription>
      </Alert>

      <ObjectiveEditForm v-if="manage && editing" :key="objective.id" v-model:error="error" :objective="objective" @done="reset" />

      <section class="rounded-xl border bg-background" :aria-label="t('objectives.keyResults')">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b px-5 py-4">
          <div>
            <h2 class="font-medium">{{ t('objectives.keyResults') }}</h2>
            <KeyResultPips v-if="objective.key_results.length" class="mt-1 text-xs text-muted-foreground" :done="krDone" :total="objective.key_results.length" />
          </div>
          <Button v-if="manage && !addingKr" size="sm" variant="outline" data-testid="kr-add" @click="addingKr = true"><Plus aria-hidden="true" />{{ t('objectives.addKeyResult') }}</Button>
        </div>
        <div v-if="manage && addingKr" class="border-b p-5">
          <KeyResultForm v-model:error="error" :objective-id="objective.id" @done="reset" />
        </div>
        <ul class="divide-y">
          <KeyResultItem v-for="k in objective.key_results" :key="`${k.id}-${editorReset}`" v-model:error="error" :objective="objective" :key-result="k" />
          <li v-if="!objective.key_results.length" class="px-4 py-8 text-center text-sm text-muted-foreground">
            {{ manage ? t('objectives.noKrYet') : t('objectives.noKrRead') }}
          </li>
        </ul>
      </section>

      <div class="grid items-start gap-5 lg:grid-cols-3">
        <CoverageSection :key="objective.id" v-model:error="error" :objective="objective" />
        <MilestonesSection :key="objective.id" v-model:error="error" :objective="objective" />
        <ObserversCard :key="objective.id" v-model:error="error" :objective="objective" />
      </div>
    </template>
    <p v-else-if="!loadError" class="text-sm text-muted-foreground">{{ t('common.loading') }}</p>
  </div>
</template>
