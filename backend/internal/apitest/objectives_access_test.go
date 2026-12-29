package apitest

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

type objectiveListDTO struct {
	Total int `json:"total"`
	Items []struct {
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		ScopeTeam *struct {
			Name string `json:"name"`
		} `json:"scope_team"`
		ScopeProject *struct {
			Name string `json:"name"`
		} `json:"scope_project"`
		KeyResultsTotal int `json:"key_results_total"`
		KeyResultsDone  int `json:"key_results_done"`
	} `json:"items"`
	Counts map[string]int `json:"counts"`
}

func listObjectives(t *testing.T, c *Client, query string) objectiveListDTO {
	t.Helper()
	var l objectiveListDTO
	c.Get("/api/objectives"+query).Expect(t, http.StatusOK).JSON(t, &l)
	return l
}

func seesObjectives(t *testing.T, c *Client) bool {
	t.Helper()
	var me struct {
		Sees bool `json:"sees_objectives"`
	}
	c.Get("/api/me").Expect(t, http.StatusOK).JSON(t, &me)
	return me.Sees
}

// Spec 026, RF-1 to RF-5 and RF-7 to RF-14.
func TestObjectiveObservers(t *testing.T) {
	s := newWorkSetup(t)
	dir := s.env.As(s.env.CreateUser(UserSpec{Name: "Dora", Email: "dora@x.com", Roles: []string{"director"}}))
	// Out of the scope of the lead, who sees it anyway.
	o := s.objective(t, s.admin, map[string]any{"scope": "equipo", "scope_team_id": s.other})
	mine := s.objective(t, s.admin, map[string]any{"scope": "organizacion", "owner_id": s.memberID})
	path := "/api/objectives/" + o.ID.String()

	for name, c := range map[string]*Client{"admin": s.admin, "director": dir, "lead": s.lead} {
		c.Get(path).Expect(t, http.StatusOK)
		if l := listObjectives(t, c, ""); l.Total != 2 || !seesObjectives(t, c) {
			t.Errorf("%s sees %d objectives (RF-1)", name, l.Total)
		}
	}
	// The member owns one; belonging to the team or being a viewer gives nothing.
	if l := listObjectives(t, s.member, ""); l.Total != 1 || l.Items[0].ID != mine.ID || !seesObjectives(t, s.member) {
		t.Errorf("owner sees %+v (RF-2)", l)
	}
	for _, c := range []*Client{s.outsider, s.viewer} {
		c.Get(path).Expect(t, http.StatusNotFound, "not_found")
		if l := listObjectives(t, c, ""); l.Total != 0 || len(l.Items) != 0 || l.Counts["borrador"] != 0 || seesObjectives(t, c) {
			t.Errorf("no access, but got %+v (RF-4, RF-5)", l)
		}
	}

	add := func(c *Client, id uuid.UUID) *Response {
		return c.Post(path+"/observers", map[string]any{"id": id})
	}
	add(s.lead, s.outsiderID).Expect(t, http.StatusForbidden, "forbidden") // sees it, does not manage it
	add(s.admin, uuid.New()).Expect(t, http.StatusBadRequest, "invalid_observer")
	inactive := s.env.CreateUser(UserSpec{Name: "Ina", Email: "ina@x.com", Roles: []string{"member"}, Status: "inactive"})
	add(s.admin, inactive).Expect(t, http.StatusBadRequest, "invalid_observer")
	add(s.admin, s.outsiderID).Expect(t, http.StatusOK)
	var out struct {
		Observers []struct {
			ID   uuid.UUID `json:"id"`
			Name string    `json:"name"`
		} `json:"observers"`
	}
	add(s.admin, s.outsiderID).Expect(t, http.StatusOK).JSON(t, &out) // RF-10
	if len(out.Observers) != 1 || out.Observers[0].Name != "Otto" {
		t.Fatalf("observers = %+v", out.Observers)
	}

	// At once, that objective only and read only (RF-11).
	var seen objectiveDTO
	s.outsider.Get(path).Expect(t, http.StatusOK).JSON(t, &seen)
	if l := listObjectives(t, s.outsider, ""); l.Total != 1 || l.Items[0].ID != o.ID || seen.Can.Manage || !seesObjectives(t, s.outsider) {
		t.Fatalf("observer sees %+v", l)
	}
	s.outsider.Get("/api/objectives/"+mine.ID.String()).Expect(t, http.StatusNotFound, "not_found")
	add(s.outsider, s.memberID).Expect(t, http.StatusForbidden, "forbidden")
	s.outsider.Post(path+"/cancel", map[string]any{"version": o.Version}).Expect(t, http.StatusForbidden, "forbidden")

	// Also in a cancelled objective (RF-7), and access ends with it (RF-12).
	s.admin.Post(path+"/cancel", map[string]any{"version": o.Version}).Expect(t, http.StatusOK)
	remove := func() *Response { return s.admin.Do(http.MethodDelete, path+"/observers/"+s.outsiderID.String(), nil) }
	remove().Expect(t, http.StatusOK)
	remove().Expect(t, http.StatusNotFound, "not_found")
	s.outsider.Get(path).Expect(t, http.StatusNotFound, "not_found")
	if seesObjectives(t, s.outsider) {
		t.Error("still offered after the removal")
	}

	// One audit entry each, with the person (RF-13).
	for _, action := range []string{"objective.observer_added", "objective.observer_removed"} {
		var n int
		if err := s.env.Store.Pool.QueryRow(t.Context(), `SELECT count(*) FROM audit_log WHERE action = $1 AND target_id = $2
			AND coalesce(after, before) ->> 'user_id' = $3`, action, o.ID.String(), s.outsiderID.String()).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%s audited %d times", action, n)
		}
	}
}

// Spec 026, RF-15 to RF-18.
func TestObjectiveListing(t *testing.T) {
	s := newWorkSetup(t)
	hidden := s.project(t, s.admin, map[string]any{"identifier": "AJE", "name": "Ajeno", "team_id": s.other})
	s.objective(t, s.admin, map[string]any{"title": "Ajeno", "scope": "proyecto", "scope_project_id": hidden.ID})
	o := s.objective(t, s.lead, map[string]any{"title": "Atención 100%", "scope": "equipo", "scope_team_id": s.bi,
		"period_start": "2025-01-01", "period_end": "2025-12-31"})
	path := "/api/objectives/" + o.ID.String()
	for _, current := range []int{10, 4} {
		s.lead.Post(path+"/key-results", map[string]any{"title": "KR", "start_value": 0, "target_value": 10, "current_value": current, "calc_mode": "manual"}).
			Expect(t, http.StatusCreated)
	}
	s.lead.Post(path+"/activate", map[string]any{"version": o.Version}).Expect(t, http.StatusOK)

	// The active one first, although its period is older.
	l := listObjectives(t, s.lead, "")
	if l.Total != 2 || l.Items[0].ID != o.ID || l.Counts["activo"] != 1 || l.Counts["borrador"] != 1 || l.Counts["cerrado"] != 0 {
		t.Fatalf("list = %+v", l)
	}
	if it := l.Items[0]; it.ScopeTeam == nil || it.ScopeTeam.Name != "BI" || it.KeyResultsTotal != 2 || it.KeyResultsDone != 1 {
		t.Errorf("row = %+v", it)
	}
	if it := l.Items[1]; it.ScopeProject == nil || it.ScopeProject.Name != "" {
		t.Errorf("name of a project the lead does not see: %+v", it)
	}
	// The status filter narrows the rows, not the counts.
	if l := listObjectives(t, s.lead, "?status=activo"); l.Total != 1 || len(l.Items) != 1 || l.Counts["borrador"] != 1 {
		t.Errorf("by status = %+v", l)
	}
	if l := listObjectives(t, s.lead, "?q=atencion%20100%25"); l.Total != 1 || l.Counts["borrador"] != 0 {
		t.Errorf("by title = %+v", l)
	}
	if l := listObjectives(t, s.lead, "?owner_id="+s.leadID.String()); l.Total != 1 {
		t.Errorf("by owner = %+v", l)
	}
}
