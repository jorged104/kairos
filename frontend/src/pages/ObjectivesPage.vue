<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { Plus, SlidersHorizontal, Target } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { listObjectives } from '@/api/work'
import NativeSelect from '@/components/NativeSelect.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useErrorMessage } from '@/composables/useErrorMessage'
import NewObjective from '@/features/objectives/NewObjective.vue'
import ObjectiveRow from '@/features/objectives/ObjectiveRow.vue'
import { useAuthStore } from '@/stores/auth'
import { OBJECTIVE_SCOPES, type ObjectiveStatus } from '@/types/work'

// Objectives the user sees, by status (spec 026, RF-15 to RF-20).
const OBJECTIVE_ORDER: ObjectiveStatus[] = ['activo', 'borrador', 'cerrado', 'cancelado']
const TABS = ['' as const, ...OBJECTIVE_ORDER]
const { t } = useI18n()
const router = useRouter()
const auth = useAuthStore()
const errorMessage = useErrorMessage()
const canCreate = computed(() => auth.can('objectives:create:all', 'objectives:create:team'))
const creating = ref(false)

const status = ref<'' | ObjectiveStatus>('')
const blank = () => ({ text: '', scope: '', from: '', to: '', mine: false })
const filters = ref(blank())
const text = refDebounced(computed(() => filters.value.text.trim()), 250)
const page = ref(1)
const criteria = computed(() => ({
  status: status.value,
  q: text.value,
  scope: filters.value.scope,
  from: filters.value.from,
  to: filters.value.to,
  owner_id: filters.value.mine ? (auth.me?.id ?? '') : '',
}))
watch(criteria, () => (page.value = 1))
const query = computed(() => ({ ...criteria.value, page: page.value }))
const { data, error } = useQuery({
  queryKey: ['objectives', computed(() => auth.me?.id), query],
  queryFn: () => listObjectives(query.value),
  // Only keep previous pages and filters within the same account.
  placeholderData: (previous, previousQuery) => previousQuery?.queryKey[1] === auth.me?.id ? previous : undefined,
})
const pages = computed(() => (data.value ? Math.max(1, Math.ceil(data.value.total / data.value.page_size)) : 1))
const count = (s: '' | ObjectiveStatus) => {
  const c = data.value?.counts
  if (!c) return 0
  return s ? c[s] : Object.values(c).reduce((a, b) => a + b, 0)
}
const more = ref(false)
// How many of the folded filters are on.
const folded = computed(() => [filters.value.scope, filters.value.from, filters.value.to].filter(Boolean).length)
// The API sorts by status, so each group is a run of the page.
const groups = computed(() =>
  OBJECTIVE_ORDER.map((s) => ({ status: s, items: (data.value?.items ?? []).filter((o) => o.status === s) })).filter((g) => g.items.length),
)
const filtered = computed(() => Object.values(criteria.value).some(Boolean))
function clear() {
  filters.value = blank()
  status.value = ''
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="font-heading text-xl font-semibold">{{ t('objectives.title') }}</h1>
        <p class="text-sm text-muted-foreground">{{ t('objectives.subtitle') }}</p>
      </div>
      <Button v-if="canCreate && !creating" data-testid="objective-new" @click="creating = true">
        <Plus aria-hidden="true" />{{ t('objectives.new') }}
      </Button>
    </div>

    <NewObjective v-if="creating" @created="(o) => router.push(`/objectives/${o.id}`)" @cancel="creating = false" />

    <div class="flex flex-col gap-3">
      <div class="flex gap-1 overflow-x-auto border-b" role="group" :aria-label="t('objectives.status')">
        <button
          v-for="s in TABS"
          :key="s"
          type="button"
          class="-mb-px flex shrink-0 items-center gap-1.5 border-b-2 px-3 py-2 text-sm outline-none focus-visible:bg-muted"
          :class="status === s ? 'border-primary font-medium text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'"
          :aria-pressed="status === s"
          :data-testid="`objective-tab-${s || 'todos'}`"
          @click="status = s"
        >
          {{ s ? t(`objectives.statuses.${s}`) : t('objectives.all') }}
          <span class="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums">{{ count(s) }}</span>
        </button>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <Input v-model="filters.text" type="search" class="w-full bg-background sm:w-72" :placeholder="t('objectives.searchTitle')" :aria-label="t('objectives.searchTitle')" />
        <Button variant="outline" :aria-expanded="more" data-testid="objective-filters" @click="more = !more">
          <SlidersHorizontal aria-hidden="true" />{{ t('objectives.filters') }}<span v-if="folded" class="tabular-nums">({{ folded }})</span>
        </Button>
        <label class="flex h-8 cursor-pointer items-center gap-2 px-2">
          <input v-model="filters.mine" type="checkbox" class="size-4 accent-primary" />{{ t('objectives.mine') }}
        </label>
        <Button v-if="filtered" variant="ghost" size="sm" @click="clear">{{ t('objectives.clear') }}</Button>
      </div>
      <div v-if="more" class="grid gap-3 rounded-xl border bg-background p-4 text-sm sm:grid-cols-3">
        <label class="flex flex-col gap-1.5">{{ t('objectives.scope') }}
          <NativeSelect v-model="filters.scope">
            <option value="">{{ t('objectives.anyScope') }}</option>
            <option v-for="s in OBJECTIVE_SCOPES" :key="s" :value="s">{{ t(`objectives.scopes.${s}`) }}</option>
          </NativeSelect>
        </label>
        <label class="flex flex-col gap-1.5">{{ t('objectives.overlapFrom') }}<Input v-model="filters.from" type="date" /></label>
        <label class="flex flex-col gap-1.5">{{ t('objectives.overlapTo') }}<Input v-model="filters.to" type="date" /></label>
      </div>
    </div>

    <Alert v-if="error" variant="destructive" role="alert">
      <AlertDescription>{{ errorMessage(error) }}</AlertDescription>
    </Alert>

    <template v-if="data">
      <section v-for="g in groups" :key="g.status" class="flex flex-col gap-3" :aria-label="t(`objectives.groups.${g.status}`)">
        <h2 v-if="!status" class="text-sm font-medium">{{ t(`objectives.groups.${g.status}`) }}</h2>
        <ul :class="g.status === 'activo' ? 'grid gap-4 lg:grid-cols-2' : 'divide-y rounded-xl border bg-background'">
          <ObjectiveRow v-for="o in g.items" :key="o.id" :objective="o" />
        </ul>
      </section>
      <div v-if="!data.items.length" class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-4 py-12 text-center text-sm text-muted-foreground" data-testid="objectives-empty">
        <Target class="size-6" aria-hidden="true" />
        {{ filtered ? t('objectives.noneFound') : t('objectives.noneYet') }}
        <Button v-if="filtered" size="sm" variant="outline" @click="clear">{{ t('objectives.clear') }}</Button>
      </div>
      <div v-if="pages > 1" class="flex items-center justify-between text-sm text-muted-foreground">
        <span>{{ t('common.pageOf', { page: data.page, pages, total: data.total }) }}</span>
        <div class="flex gap-2">
          <Button variant="outline" size="sm" :disabled="page <= 1" @click="page--">{{ t('common.previous') }}</Button>
          <Button variant="outline" size="sm" :disabled="page >= pages" @click="page++">{{ t('common.next') }}</Button>
        </div>
      </div>
    </template>
    <p v-else-if="!error" class="text-sm text-muted-foreground">{{ t('common.loading') }}</p>
  </div>
</template>
