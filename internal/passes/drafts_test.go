package passes_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/api"
	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/passes"
)

type draftWriter struct {
	writes
	drafts  map[string]string
	refuse  map[string]bool
	sent    []string
	refused int
}

func (w *draftWriter) ProposeChange(_ context.Context, _ string, req api.ChangeRequest) (*api.Change, error) {
	w.sent = append(w.sent, req.DraftID)
	if req.DraftID != "" && w.refuse[req.DraftID] {
		w.refused++
		return nil, &api.APIError{StatusCode: http.StatusNotFound, Code: api.CodeDraftNotFound}
	}
	id := firstNonEmpty(req.Target.PageID, "pg_"+req.Target.Slug)
	return &api.Change{ID: "chg", Op: req.Op, Status: "applied", Page: api.PageRef{ID: id, Slug: req.Target.Slug}, DraftID: w.drafts[id]}, nil
}

func (w *draftWriter) ImportVerbatim(_ context.Context, _ string, req api.VerbatimRequest) (*api.VerbatimResult, error) {
	id := "pg_" + req.Page.Slug
	return &api.VerbatimResult{Change: &api.Change{ID: "chg_v", Op: api.OpImport, Status: "applied", Page: api.PageRef{ID: id, Slug: req.Page.Slug}, DraftID: w.drafts[id]}}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func TestSinkSendsTheDraftTheServerReturned(t *testing.T) {
	w := &draftWriter{drafts: map[string]string{"pg_1": "drf_1", "pg_new": "drf_new"}}
	d := passes.NewDrafts(nil)
	s := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1", Drafts: d}
	ctx := context.Background()
	for range 2 {
		if _, err := s.Change(ctx, api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}}); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := s.Change(ctx, api.ChangeRequest{Op: api.OpCreate, Target: api.ChangeTarget{SpaceID: "sp_1", Slug: "new"}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Change(ctx, api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_new"}}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"", "drf_1", "", "drf_new", "drf_new"}; !reflect.DeepEqual(w.sent, want) {
		t.Fatalf("sent drafts = %q, want %q", w.sent, want)
	}
	want := []passes.DraftRef{{PageID: "pg_1", DraftID: "drf_1"}, {PageID: "pg_new", SpaceID: "sp_1", Slug: "new", DraftID: "drf_new"}}
	if got := d.Refs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("refs = %+v, want %+v", got, want)
	}
}

func TestSinkWithoutDraftsFromAnOlderServer(t *testing.T) {
	w := &draftWriter{}
	d := passes.NewDrafts(nil)
	s := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1", Drafts: d}
	for range 3 {
		if _, err := s.Change(context.Background(), api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}}); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"", "", ""}; !reflect.DeepEqual(w.sent, want) {
		t.Fatalf("sent drafts = %q", w.sent)
	}
	if d.Refs() != nil {
		t.Fatalf("refs = %+v", d.Refs())
	}
	nilSink := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1"}
	if _, err := nilSink.Change(context.Background(), api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}}); err != nil {
		t.Fatal(err)
	}
}

func TestSinkRetriesWithoutARefusedDraft(t *testing.T) {
	w := &draftWriter{drafts: map[string]string{"pg_1": "drf_2"}, refuse: map[string]bool{"drf_old": true}}
	d := passes.NewDrafts([]passes.DraftRef{{PageID: "pg_1", DraftID: "drf_old"}})
	s := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1", Drafts: d}
	c, err := s.Change(context.Background(), api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.DraftID != "drf_2" || w.refused != 1 || !reflect.DeepEqual(w.sent, []string{"drf_old", ""}) {
		t.Fatalf("change = %+v sent = %q refused = %d", c, w.sent, w.refused)
	}
	if got := d.ForPage("pg_1"); got != "drf_2" {
		t.Fatalf("draft = %q", got)
	}
}

func TestSinkKeepsTheDraftOfAVerbatimImport(t *testing.T) {
	w := &draftWriter{drafts: map[string]string{"pg_intro": "drf_v"}}
	d := passes.NewDrafts(nil)
	s := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1", Drafts: d}
	if _, err := s.Verbatim(context.Background(), api.VerbatimRequest{Page: api.VerbatimPage{Slug: "intro"}}); err != nil {
		t.Fatal(err)
	}
	if got := d.ForPage("pg_intro"); got != "drf_v" {
		t.Fatalf("draft = %q", got)
	}
	if got := passes.DraftOf(d.Refs(), "", "", "intro"); got != "drf_v" {
		t.Fatalf("draft by slug = %q", got)
	}
}

type queryAPI struct {
	*fakeAPI
	queries []api.PageQuery
	refuse  string
}

func (q *queryAPI) Page(ctx context.Context, id string, pq api.PageQuery) (*api.PageContent, error) {
	q.queries = append(q.queries, pq)
	if pq.DraftID != "" && pq.DraftID == q.refuse {
		return nil, &api.APIError{StatusCode: http.StatusConflict, Code: api.CodeConflict, Fields: map[string]any{"reason": api.CodeDraftNotOpen}}
	}
	return q.fakeAPI.Page(ctx, id, pq)
}

func (q *queryAPI) PageBySlug(ctx context.Context, spaceID, slug string, pq api.PageQuery) (*api.PageContent, error) {
	q.queries = append(q.queries, pq)
	return q.fakeAPI.PageBySlug(ctx, spaceID, slug, pq)
}

func TestDraftReadsNameTheRunDraft(t *testing.T) {
	fake := newFakeAPI()
	fake.addPage("sp_1", &api.PageContent{Page: api.PageInfo{ID: "pg_1", Slug: "one"}})
	fake.addPage("sp_1", &api.PageContent{Page: api.PageInfo{ID: "pg_2", Slug: "two"}})
	q := &queryAPI{fakeAPI: fake, refuse: "drf_closed"}
	d := passes.NewDrafts([]passes.DraftRef{{PageID: "pg_1", SpaceID: "sp_1", Slug: "one", DraftID: "drf_1"}, {PageID: "pg_2", DraftID: "drf_closed"}})
	c := passes.DraftReads(q, d)
	ctx := context.Background()
	draft := api.PageQuery{State: "draft", Format: "json"}
	if _, err := c.Page(ctx, "pg_1", draft); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PageBySlug(ctx, "sp_1", "one", draft); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Page(ctx, "pg_1", api.PageQuery{State: "published"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Page(ctx, "pg_1", api.PageQuery{State: "draft", Language: "fr"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Page(ctx, "pg_2", draft); err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(q.queries))
	for _, pq := range q.queries {
		got = append(got, pq.DraftID)
	}
	if want := []string{"drf_1", "drf_1", "", "", "drf_closed", ""}; !reflect.DeepEqual(got, want) {
		t.Fatalf("read drafts = %q, want %q", got, want)
	}
	if d.ForPage("pg_2") != "" {
		t.Fatal("refused draft kept")
	}
	if passes.DraftReads(q, nil) != passes.API(q) {
		t.Fatal("nil drafts must not wrap")
	}
}

func TestDraftOf(t *testing.T) {
	refs := []passes.DraftRef{{PageID: "pg_1", SpaceID: "sp_1", Slug: "one", DraftID: "drf_1"}, {SpaceID: "sp_2", Slug: "two", DraftID: "drf_2"}}
	cases := []struct {
		pageID, spaceID, slug, want string
	}{
		{"pg_1", "", "", "drf_1"},
		{"", "", "one", "drf_1"},
		{"", "sp_2", "two", "drf_2"},
		{"", "sp_1", "two", ""},
		{"pg_9", "", "", ""},
		{"", "", "", ""},
	}
	for _, tc := range cases {
		if got := passes.DraftOf(refs, tc.pageID, tc.spaceID, tc.slug); got != tc.want {
			t.Errorf("DraftOf(%q, %q, %q) = %q, want %q", tc.pageID, tc.spaceID, tc.slug, got, tc.want)
		}
	}
}

type proposalWriter struct {
	writes
	proposals map[string]string
}

func (w *proposalWriter) ProposeChange(_ context.Context, _ string, req api.ChangeRequest) (*api.Change, error) {
	draft := firstNonEmpty(req.DraftID, "drf_1")
	return &api.Change{ID: "chg", Op: req.Op, Status: "pending", Page: api.PageRef{ID: req.Target.PageID}, DraftID: draft, ProposalID: w.proposals[draft], ReviewURL: w.proposals[draft] + "/review"}, nil
}

func TestSinkKeepsTheChangeRequestOfADraft(t *testing.T) {
	w := &proposalWriter{proposals: map[string]string{"drf_1": "prop_1"}}
	d := passes.NewDrafts(nil)
	s := &passes.PlatformSink{W: w, RunID: "prun_1", RunPassID: "ppr_1", Drafts: d}
	if _, err := s.Change(context.Background(), api.ChangeRequest{Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}}); err != nil {
		t.Fatal(err)
	}
	ref := passes.RefOf(d.Refs(), "pg_1", "", "")
	if ref.DraftID != "drf_1" || ref.ProposalID != "prop_1" || ref.ReviewURL != "prop_1/review" {
		t.Fatalf("ref = %+v", ref)
	}
	d.Remember(passes.DraftRef{PageID: "pg_1", DraftID: "drf_1"})
	if got := passes.RefOf(d.Refs(), "pg_1", "", ""); got.ProposalID != "prop_1" {
		t.Fatalf("same draft lost its change request: %+v", got)
	}
	d.Remember(passes.DraftRef{PageID: "pg_1", DraftID: "drf_2"})
	if got := passes.RefOf(d.Refs(), "pg_1", "", ""); got.DraftID != "drf_2" || got.ProposalID != "" || got.ReviewURL != "" {
		t.Fatalf("a new draft kept the old change request: %+v", got)
	}
}
