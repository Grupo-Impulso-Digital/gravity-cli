package run_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/api"
	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/passes"
	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/run"
)

func TestReplayKeepsDraftsAndTheRecordingPersistsThem(t *testing.T) {
	r := newRepo(t)
	wm := r.commit("init", map[string]string{"README.md": "x"})
	r.commit("feat: refunds api", map[string]string{"api/openapi.yaml": spec})
	p := newPlatform(t)
	p.plan.Passes = []api.PlanPass{refPass("developer-api", wm)}
	m := manifest(t, "")
	e := newEnv(t, p, r, m)
	res, err := run.Execute(context.Background(), e.Env, manualOpts(api.ModeDry))
	if err != nil {
		t.Fatal(err)
	}
	if res.Drafts != nil {
		t.Fatalf("dry drafts = %+v", res.Drafts)
	}
	rec := run.NewRecording(res, "github.com/acme/billing-api", m.Hash, time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC))
	target := rec.Passes[0].Recorded.Changes[0].Target
	if rec.Passes[0].Recorded.Changes[0].DraftID != "" {
		t.Fatal("a dry run records no draft")
	}
	rec.Drafts = []passes.DraftRef{{SpaceID: target.SpaceID, Slug: target.Slug, PageID: target.PageID, DraftID: "drf_old"}}
	dir := t.TempDir()
	if _, err := run.SaveRecording(dir, rec); err != nil {
		t.Fatal(err)
	}
	loaded, err := run.LoadRecording(dir, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Drafts, rec.Drafts) {
		t.Fatalf("loaded drafts = %+v", loaded.Drafts)
	}
	p.routes["POST /api/v1/runs/prun_1/changes"] = func(w http.ResponseWriter, _ *http.Request, body map[string]any) {
		reply(w, 201, map[string]any{"change": map[string]any{"id": "chg_1", "op": body["op"], "status": "applied", "page": map[string]any{"id": "pg_9", "slug": target.Slug}, "draftId": "drf_new"}})
	}
	out, err := run.Replay(context.Background(), e.Env, manualOpts(api.ModeWrite), loaded)
	if err != nil {
		t.Fatal(err)
	}
	changes := p.find("POST", "/changes")
	if len(changes) != 1 || changes[0].Body["draftId"] != "drf_old" {
		t.Fatalf("changes = %+v", changes)
	}
	if passes.DraftOf(out.Drafts, "pg_9", "", "") != "drf_new" {
		t.Fatalf("result drafts = %+v", out.Drafts)
	}
}

func TestWriteRunAgainstAServerWithoutDrafts(t *testing.T) {
	r := newRepo(t)
	wm := r.commit("init", map[string]string{"README.md": "x"})
	r.commit("feat: refunds api", map[string]string{"api/openapi.yaml": spec})
	p := newPlatform(t)
	p.plan.Passes = []api.PlanPass{refPass("developer-api", wm)}
	e := newEnv(t, p, r, manifest(t, ""))
	res, err := run.Execute(context.Background(), e.Env, manualOpts(api.ModeWrite))
	if err != nil {
		t.Fatal(err)
	}
	changes := p.find("POST", "/changes")
	if len(changes) == 0 {
		t.Fatal("no change written")
	}
	for _, c := range changes {
		if _, sent := c.Body["draftId"]; sent {
			t.Fatalf("draftId sent to an older server: %+v", c.Body)
		}
	}
	for _, c := range p.find("GET", "/api/v1/content/pages") {
		if _, sent := c.Query["draftId"]; sent {
			t.Fatalf("draftId read from an older server: %+v", c.Query)
		}
	}
	if res.Drafts != nil {
		t.Fatalf("drafts = %+v", res.Drafts)
	}
}
