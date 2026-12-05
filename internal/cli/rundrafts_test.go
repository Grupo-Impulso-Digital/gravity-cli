package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/api"
	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/passes"
	engine "github.com/Grupo-Impulso-Digital/gravity-cli/internal/run"
	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/ui"
)

func TestResultPagesShowTheirDraft(t *testing.T) {
	drafts := []passes.DraftRef{{PageID: "pg_1", Slug: "refunds", DraftID: "0f3c9a1e-7b2d-4c55-9e10-aa11bb22cc33", ProposalID: "7d2e4f10-aaaa-bbbb-cccc-000000000001", ReviewURL: "/app/sites/docs/changes/7d2e4f10"}, {SpaceID: "sp_1", Slug: "payouts", DraftID: "drf_2"}}
	rep := &passes.Report{}
	rep.Impact = []api.Impact{{Page: api.PageRef{ID: "pg_1", Slug: "refunds", Title: "Refunds"}, Action: api.OpUpdate, Reason: "spec changed"}, {Page: api.PageRef{Slug: "other"}, Action: api.OpCreate}}
	res := &engine.Result{Mode: api.ModeWrite, Drafts: drafts, Passes: []engine.PassResult{{Name: "developer-api", Kind: "reference", Target: "api", Status: api.StatusSucceeded, Report: rep}}}
	pages := changePages(res)
	if len(pages) != 2 || pages[0].DraftID != drafts[0].DraftID || pages[0].ProposalID != drafts[0].ProposalID || pages[0].ReviewURL != drafts[0].ReviewURL || pages[1].DraftID != "" || pages[1].ProposalID != "" {
		t.Fatalf("pages = %+v", pages)
	}
	recorded := recordedPages("developer-api", passes.Recorded{Changes: []api.ChangeRequest{{Op: api.OpCreate, Target: api.ChangeTarget{SpaceID: "sp_1", Slug: "payouts"}}}}, drafts)
	if len(recorded) != 1 || recorded[0].DraftID != "drf_2" {
		t.Fatalf("recorded = %+v", recorded)
	}
	var out bytes.Buffer
	p := ui.New(&out, &out, ui.Options{})
	renderRunResult(p, res, &runData{Pages: pages}, nil)
	text := out.String()
	if !strings.Contains(text, "refunds  Refunds  draft 0f3c9a1e  change request 7d2e4f10") {
		t.Fatalf("missing draft in\n%s", text)
	}
	if strings.Count(text, "draft ") != 1 {
		t.Fatalf("only pages with a draft show one:\n%s", text)
	}
}
