import { useMutation, useQueryClient } from '@tanstack/vue-query'
import type { Ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Objective } from '@/types/work'

/**
 * Changes of one objective: each one answers with the whole objective, which
 * replaces the page. All of them report to the same error.
 */
export function useObjectiveChange(error: Ref<unknown>) {
  const qc = useQueryClient()
  const auth = useAuthStore()
  // after runs once the change is saved, e.g. to clear its form.
  return function change<A = void>(fn: (arg: A) => Promise<Objective>, after?: (arg: A) => void) {
    return useMutation({
      mutationFn: fn,
      onMutate: () => ({ userId: auth.me?.id }),
      onSuccess: (o: Objective, arg: A, origin) => {
        // A response from a closed session must not repopulate another user's cache.
        if (origin?.userId !== auth.me?.id) return
        error.value = null
        after?.(arg)
        qc.setQueryData(['objective', o.id, origin?.userId], o)
        return qc.invalidateQueries({ queryKey: ['objectives'] })
      },
      onError: (e) => (error.value = e),
    })
  }
}
