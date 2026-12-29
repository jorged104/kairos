package objectives

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"openscum/internal/authz"
	"openscum/internal/db/sqlc"
	"openscum/internal/projects"
)

// Spec 025. Only direct links are stored. Resolve membership before checking
// visibility so overlapping programs count each hidden project just once.
func loadCoverage(ctx context.Context, q *sqlc.Queries, p *authz.Principal, out *Objective) error {
	links, err := q.ObjectiveProjects(ctx, out.ID)
	if err != nil {
		return fmt.Errorf("leer proyectos del objetivo: %w", err)
	}
	if len(links) == 0 {
		return nil
	}
	direct := make(map[uuid.UUID]bool, len(links))
	for _, link := range links {
		direct[link.ID] = true
	}

	rows, err := q.PortfolioProjects(ctx)
	if err != nil {
		return fmt.Errorf("leer árbol del portafolio: %w", err)
	}
	parents := make(map[uuid.UUID]*uuid.UUID, len(rows))
	programs := make(map[uuid.UUID]string)
	for _, row := range rows {
		parents[row.ID] = row.ParentID
		if direct[row.ID] && row.IsProgram && row.Lifecycle != projects.LifecycleArchived {
			// An empty key still grants coverage, never visibility.
			programs[row.ID] = ""
			if p.SeesProject(authz.ProjectRef{ID: row.ID, TeamID: row.TeamID, OwnerID: row.OwnerID}) {
				programs[row.ID] = row.Identifier
			}
		}
	}

	// Walk through archived intermediate nodes, as in the portfolio.
	for _, row := range rows {
		covered := direct[row.ID]
		var keys []string
		if row.Lifecycle != projects.LifecycleArchived {
			for parent := row.ParentID; parent != nil; parent = parents[*parent] {
				if key, ok := programs[*parent]; ok {
					covered = true
					if key != "" {
						keys = append(keys, key)
					}
				}
			}
		}
		if !covered {
			continue
		}
		if !p.SeesProject(authz.ProjectRef{ID: row.ID, TeamID: row.TeamID, OwnerID: row.OwnerID}) {
			out.HiddenProjects++
			continue
		}
		out.Projects = append(out.Projects, ProjectLink{
			ID: row.ID, Identifier: row.Identifier, Name: row.Name, Lifecycle: row.Lifecycle,
			IsProgram: row.IsProgram, Inherited: !direct[row.ID], ProgramKeys: keys,
		})
	}
	return nil
}
