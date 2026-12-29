import { listProjects } from '@/api/work'
import type { Objective, ProjectSummary } from '@/types/work'

export async function objectiveProjects() {
  const projects = new Map<string, ProjectSummary>()
  for (let page = 1; ; page++) {
    const result = await listProjects({ page, page_size: 100 })
    for (const project of result.items) projects.set(project.id, project)
    if (!result.items.length || page * result.page_size >= result.total) return [...projects.values()]
  }
}

export function linkOptions(projects: ProjectSummary[], linked: Objective['projects'], search: string) {
  const direct = new Set(linked.filter((p) => !p.inherited).map((p) => p.id))
  const query = search.trim().toLocaleLowerCase()
  return projects.filter((p) => !direct.has(p.id) && `${p.identifier} ${p.name}`.toLocaleLowerCase().includes(query))
}
