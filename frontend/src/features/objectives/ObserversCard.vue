<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { Plus, X } from '@lucide/vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listUsers } from '@/api/admin'
import { linkObjective, unlinkObjective } from '@/api/work'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import AvatarStack from '@/features/work/AvatarStack.vue'
import type { Objective } from '@/types/work'
import { useObjectiveChange } from './useObjectiveChange'

// People who see the objective without managing it, chosen by who manages it,
// also once it is closed (spec 026, RF-7 to RF-14).
const props = defineProps<{ objective: Objective }>()
const error = defineModel<unknown>('error')
const { t } = useI18n()
const change = useObjectiveChange(error)
const manage = computed(() => props.objective.can.status)
const adding = ref(false)
const search = ref('')
const q = refDebounced(computed(() => search.value.trim()), 250)
const { data } = useQuery({
  queryKey: computed(() => ['users', 'observers', q.value]),
  queryFn: () => listUsers({ q: q.value, status: 'active', page_size: 20 }),
  enabled: computed(() => adding.value && q.value.length > 0),
})
const found = computed(() =>
  (data.value?.items ?? []).filter((u) => u.id !== props.objective.owner.id && !props.objective.observers.some((o) => o.id === u.id)),
)
const add = change((id: string) => linkObjective(props.objective.id, 'observers', id), () => (search.value = ''))
const remove = change((id: string) => unlinkObjective(props.objective.id, 'observers', id))
</script>

<template>
  <section class="flex flex-col gap-3 rounded-xl border bg-background p-4 text-sm" :aria-label="t('objectives.observers')" data-testid="observers">
    <div>
      <h2 class="font-medium">{{ t('objectives.observers') }}</h2>
      <p v-if="manage" class="mt-1 text-xs text-muted-foreground">{{ t('objectives.observersHint') }}</p>
    </div>
    <ul v-if="objective.observers.length" class="flex flex-col gap-1">
      <li v-for="o in objective.observers" :key="o.id" class="flex min-h-7 items-center justify-between gap-2" data-testid="observer">
        <AvatarStack :people="[o]" />
        <Button v-if="manage" size="icon-sm" variant="ghost" :title="t('common.remove')" :aria-label="t('objectives.removeObserver', { name: o.name })" :disabled="remove.isPending.value" @click="remove.mutate(o.id)"><X /></Button>
      </li>
    </ul>
    <p v-else class="text-muted-foreground">{{ t('objectives.noObservers') }}</p>
    <template v-if="manage">
      <div v-if="adding" class="flex flex-col gap-1">
        <Input v-model="search" type="search" autofocus :placeholder="t('objectives.findPerson')" :aria-label="t('objectives.findPerson')" @keydown.esc="adding = false" />
        <ul v-if="q && search && found.length" class="max-h-56 overflow-y-auto rounded-lg border" data-testid="observer-found">
          <li v-for="u in found" :key="u.id">
            <button type="button" class="w-full px-2 py-1.5 text-left hover:bg-muted focus-visible:bg-muted focus-visible:outline-none" :disabled="add.isPending.value" @click="add.mutate(u.id)">{{ u.name }}</button>
          </li>
        </ul>
        <p v-else-if="q && search && data" class="px-1 text-xs text-muted-foreground">{{ t('common.empty') }}</p>
      </div>
      <Button v-else size="sm" variant="outline" class="self-start" data-testid="observer-add" @click="adding = true"><Plus aria-hidden="true" />{{ t('objectives.addObserver') }}</Button>
    </template>
  </section>
</template>
