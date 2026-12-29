import { useMutation, useQueryClient } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import type { Objective } from '@/types/work'

/**
 * Changes of one objective: each one answers with the whole objective, which
 * replaces the page. All of them report to the same error.
 */
export function useObjectiveChange(error: Ref<unknown>) {
  const qc = useQueryClient()
  // after runs once the change is saved, e.g. to clear its form.
  return function change<A = void>(fn: (arg: A) => Promise<Objective>, after?: (arg: A) => void) {
    return useMutation({
      mutationFn: fn,
      onSuccess: (o: Objective, arg: A) => {
        error.value = null
        after?.(arg)
        qc.setQueryData(['objective', o.id], o)
        return qc.invalidateQueries({ queryKey: ['objectives'] })
      },
      onError: (e) => (error.value = e),
    })
  }
}
