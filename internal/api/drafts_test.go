package api_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/api"
)

func TestDraftReadQuery(t *testing.T) {
	cases := []struct {
		q    api.PageQuery
		want string
	}{
		{api.PageQuery{State: "draft", Format: "json", DraftID: "drf_1"}, "drf_1"},
		{api.PageQuery{State: "published", DraftID: "drf_1"}, ""},
		{api.PageQuery{State: "draft", Language: "fr", DraftID: "drf_1"}, ""},
		{api.PageQuery{State: "draft"}, ""},
	}
	for _, tc := range cases {
		c, s := fixtureServer(t, 200, `{"page":{"id":"pg_1","slug":"refunds","draftId":"drf_1"},"blocks":[]}`)
		page, err := c.Page(context.Background(), "pg_1", tc.q)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.query.Get("draftId"); got != tc.want || s.query.Has("draftId") != (tc.want != "") {
			t.Fatalf("%+v: draftId = %q, want %q", tc.q, got, tc.want)
		}
		if page.Page.DraftID != "drf_1" {
			t.Fatalf("page draft = %q", page.Page.DraftID)
		}
	}
	c, s := fixtureServer(t, 200, `{"page":{"id":"pg_1","slug":"refunds"},"blocks":[]}`)
	page, err := c.PageBySlug(context.Background(), "sp_1", "refunds", api.PageQuery{State: "draft", DraftID: "drf_2"})
	if err != nil {
		t.Fatal(err)
	}
	if s.query.Get("draftId") != "drf_2" || page.Page.DraftID != "" {
		t.Fatalf("query = %v page = %+v", s.query, page.Page)
	}
}

func TestChangeDraftID(t *testing.T) {
	c, s := fixtureServer(t, 201, `{"change":{"id":"chg_1","op":"update","status":"applied","page":{"id":"pg_1","slug":"refunds"},"draftId":"drf_1","competing":false,"heldReason":null}}`)
	ch, err := c.ProposeChange(context.Background(), "prun_1", api.ChangeRequest{RunPassID: "ppr_1", Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}, DraftID: "drf_1"})
	if err != nil {
		t.Fatal(err)
	}
	if s.body["draftId"] != "drf_1" || ch.DraftID != "drf_1" {
		t.Fatalf("body = %v change = %+v", s.body, ch)
	}

	c, s = fixtureServer(t, 201, `{"change":{"id":"chg_1","op":"update","status":"applied","page":{"id":"pg_1"},"competing":false,"heldReason":null}}`)
	ch, err = c.ProposeChange(context.Background(), "prun_1", api.ChangeRequest{RunPassID: "ppr_1", Op: api.OpUpdate, Target: api.ChangeTarget{PageID: "pg_1"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, sent := s.body["draftId"]; sent || ch.DraftID != "" {
		t.Fatalf("body = %v change = %+v", s.body, ch)
	}
}

func TestDraftRefused(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{&api.APIError{StatusCode: http.StatusNotFound, Code: api.CodeDraftNotFound}, true},
		{&api.APIError{StatusCode: http.StatusForbidden, Code: api.CodeDraftNotParticipant}, true},
		{&api.APIError{StatusCode: http.StatusBadRequest, Code: api.CodeBadRequest, Fields: map[string]any{"reason": api.CodeDraftPageMismatch}}, true},
		{fmt.Errorf("wrapped: %w", &api.APIError{StatusCode: http.StatusConflict, Code: api.CodeConflict, Fields: map[string]any{"reason": api.CodeDraftNotOpen}}), true},
		{&api.APIError{StatusCode: http.StatusConflict, Code: api.CodeConflict, Fields: map[string]any{"reason": "draft_has_clashes"}}, false},
		{&api.APIError{StatusCode: http.StatusNotFound, Code: api.CodeNotFound}, false},
		{errors.New("network"), false},
	}
	for i, tc := range cases {
		if got := api.DraftRefused(tc.err); got != tc.want {
			t.Errorf("case %d: DraftRefused = %v, want %v", i, got, tc.want)
		}
	}
}
