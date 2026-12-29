package objectives

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"openscum/internal/apperr"
	"openscum/internal/authz"
	"openscum/internal/workcore"
	"openscum/pkg/httpx"
)

type Page struct {
	Items    []Summary `json:"items"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	// Counts by status with the other filters applied (spec 026, RF-18).
	Counts map[string]int64 `json:"counts"`
}

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

// seen limits a listing to the objectives the caller sees; it is
// Principal.SeesObjective in SQL (spec 026, RF-4). Managing without the read
// permission only happens to the owner: the other grants come with it.
func seen(p *authz.Principal) sq.And {
	if p.Has(authz.ObjectivesReadAll) {
		return sq.And{}
	}
	return sq.And{sq.Or{
		sq.Eq{"o.owner_id": p.UserID},
		sq.Expr("EXISTS (SELECT 1 FROM objective_observers oo WHERE oo.objective_id = o.id AND oo.user_id = ?)", p.UserID),
	}}
}

// List returns the objectives the caller sees by status, period and title
// (RF-131; spec 026, RF-16 to RF-18). Query parameters: status, scope,
// owner_id, q, from and to (periods overlapping that range), page, page_size.
func (s *Service) List(ctx context.Context, p *authz.Principal, query url.Values) (Page, error) {
	page, ok := httpx.ParsePage(query, 25, 100)
	if !ok {
		return Page{}, apperr.ErrInvalidFilter.WithDetail("field", "page")
	}
	where := seen(p)
	status := query.Get("status")
	switch status {
	case "", StatusDraft, StatusActive, StatusClosed, StatusCancelled:
	default:
		return Page{}, apperr.ErrInvalidFilter.WithDetail("field", "status")
	}
	switch v := query.Get("scope"); v {
	case "":
	case ScopeOrganization, ScopeTeam, ScopeProject:
		where = append(where, sq.Eq{"o.scope": v})
	default:
		return Page{}, apperr.ErrInvalidFilter.WithDetail("field", "scope")
	}
	if v := query.Get("owner_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return Page{}, apperr.ErrInvalidFilter.WithDetail("field", "owner_id")
		}
		where = append(where, sq.Eq{"o.owner_id": id})
	}
	if text := strings.TrimSpace(query.Get("q")); text != "" {
		where = append(where, sq.Expr("unaccent(lower(o.title)) LIKE unaccent(lower(?))", "%"+workcore.EscapeLike(text)+"%"))
	}
	for param, cond := range map[string]string{"from": "o.period_end >= ?", "to": "o.period_start <= ?"} {
		if v := query.Get(param); v != "" {
			d, err := time.Parse(time.DateOnly, v)
			if err != nil {
				return Page{}, apperr.ErrInvalidFilter.WithDetail("field", param)
			}
			where = append(where, sq.Expr(cond, d))
		}
	}

	counts, err := s.counts(ctx, where)
	if err != nil {
		return Page{}, err
	}
	total := counts[status]
	if status == "" {
		for _, n := range counts {
			total += n
		}
	} else {
		where = append(where, sq.Eq{"o.status": status})
	}
	listSQL, args, err := psql.Select("o.id", "o.title", "o.owner_id", "u.name", "o.scope", "o.period_start", "o.period_end", "o.status",
		"o.scope_team_id", "t.name", "p.id", "p.name", "p.team_id", "p.owner_id").
		From("objectives o").Join("users u ON u.id = o.owner_id").
		LeftJoin("teams t ON t.id = o.scope_team_id").LeftJoin("projects p ON p.id = o.scope_project_id").Where(where).
		OrderBy("array_position(ARRAY['activo', 'borrador', 'cerrado', 'cancelado'], o.status)", "o.period_start DESC", "o.title").Limit(uint64(page.Size)).Offset(uint64(page.Offset())).ToSql()
	if err != nil {
		return Page{}, fmt.Errorf("construir listado: %w", err)
	}
	rows, err := s.store.Pool.Query(ctx, listSQL, args...)
	if err != nil {
		return Page{}, fmt.Errorf("listar objetivos: %w", err)
	}
	defer rows.Close()
	out := Page{Items: []Summary{}, Total: total, Page: page.Number, PageSize: page.Size, Counts: counts}
	ids := []uuid.UUID{}
	for rows.Next() {
		var sm Summary
		var start, end time.Time
		var teamID, projectID, projectTeam, projectOwner *uuid.UUID
		var teamName, projectName *string
		if err := rows.Scan(&sm.ID, &sm.Title, &sm.Owner.ID, &sm.Owner.Name, &sm.Scope, &start, &end, &sm.Status,
			&teamID, &teamName, &projectID, &projectName, &projectTeam, &projectOwner); err != nil {
			return Page{}, fmt.Errorf("leer objetivo: %w", err)
		}
		sm.PeriodStart, sm.PeriodEnd = workcore.Date{Time: start}, workcore.Date{Time: end}
		if teamID != nil {
			sm.ScopeTeam = &workcore.Ref{ID: *teamID, Name: *teamName}
		}
		if projectID != nil {
			sm.ScopeProject = &workcore.Ref{ID: *projectID}
			if p.SeesProject(authz.ProjectRef{ID: *projectID, TeamID: *projectTeam, OwnerID: *projectOwner}) {
				sm.ScopeProject.Name = *projectName
			}
		}
		out.Items = append(out.Items, sm)
		ids = append(ids, sm.ID)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	// Progress of the whole page in one query.
	krs, err := s.store.KeyResultsWithCounts(ctx, ids)
	if err != nil {
		return Page{}, fmt.Errorf("leer resultados clave: %w", err)
	}
	byObjective := map[uuid.UUID][]KeyResult{}
	for _, r := range krs {
		byObjective[r.ObjectiveID] = append(byObjective[r.ObjectiveID], keyResultView(r))
	}
	for i := range out.Items {
		krs := byObjective[out.Items[i].ID]
		out.Items[i].Progress, out.Items[i].KeyResultsTotal = average(krs), len(krs)
		for _, kr := range krs {
			if kr.Progress == 100 {
				out.Items[i].KeyResultsDone++
			}
		}
	}
	return out, nil
}

// counts has every status, also the ones without objectives.
func (s *Service) counts(ctx context.Context, where sq.And) (map[string]int64, error) {
	sql, args, err := psql.Select("o.status", "count(*)").From("objectives o").Where(where).GroupBy("o.status").ToSql()
	if err != nil {
		return nil, fmt.Errorf("construir conteo: %w", err)
	}
	rows, err := s.store.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("contar objetivos: %w", err)
	}
	defer rows.Close()
	out := map[string]int64{StatusDraft: 0, StatusActive: 0, StatusClosed: 0, StatusCancelled: 0}
	for rows.Next() {
		var status string
		var n int64
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("leer conteo: %w", err)
		}
		out[status] = n
	}
	return out, rows.Err()
}
