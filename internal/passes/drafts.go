package passes

import (
	"context"
	"sync"

	"github.com/Grupo-Impulso-Digital/gravity-cli/internal/api"
)

// DraftRef is the draft the platform wrote a page's blocks to during a run.
type DraftRef struct {
	PageID     string `json:"pageId,omitempty"`
	SpaceID    string `json:"spaceId,omitempty"`
	Slug       string `json:"slug,omitempty"`
	DraftID    string `json:"draftId"`
	ProposalID string `json:"proposalId,omitempty"`
	ReviewURL  string `json:"reviewUrl,omitempty"`
}

func (r DraftRef) samePage(o DraftRef) bool {
	if r.PageID != "" && o.PageID != "" {
		return r.PageID == o.PageID
	}
	return r.SpaceID != "" && r.Slug != "" && r.SpaceID == o.SpaceID && r.Slug == o.Slug
}

// Drafts keeps, for the whole run, the draft the platform returned for each page.
type Drafts struct {
	mu   sync.Mutex
	refs []DraftRef
}

// NewDrafts returns a draft store seeded with refs kept from an earlier attempt.
func NewDrafts(seed []DraftRef) *Drafts {
	d := &Drafts{}
	for _, r := range seed {
		d.Remember(r)
	}
	return d
}

// ForPage returns the draft known for a page id.
func (d *Drafts) ForPage(pageID string) string {
	return d.find(DraftRef{PageID: pageID})
}

// ForSlug returns the draft known for a page slug in a space.
func (d *Drafts) ForSlug(spaceID, slug string) string {
	return d.find(DraftRef{SpaceID: spaceID, Slug: slug})
}

func (d *Drafts) find(key DraftRef) string {
	if d == nil || (key.PageID == "" && (key.SpaceID == "" || key.Slug == "")) {
		return ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.refs {
		if r.samePage(key) {
			return r.DraftID
		}
	}
	return ""
}

// Remember records the draft of a page, merging with what is known about the page.
func (d *Drafts) Remember(ref DraftRef) {
	if d == nil || ref.DraftID == "" || (ref.PageID == "" && (ref.SpaceID == "" || ref.Slug == "")) {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, r := range d.refs {
		if !r.samePage(ref) {
			continue
		}
		merged := DraftRef{PageID: firstOf(ref.PageID, r.PageID), SpaceID: firstOf(ref.SpaceID, r.SpaceID), Slug: firstOf(ref.Slug, r.Slug), DraftID: ref.DraftID, ProposalID: ref.ProposalID, ReviewURL: ref.ReviewURL}
		if ref.DraftID == r.DraftID {
			merged.ProposalID = firstOf(ref.ProposalID, r.ProposalID)
			merged.ReviewURL = firstOf(ref.ReviewURL, r.ReviewURL)
		}
		d.refs[i] = merged
		return
	}
	d.refs = append(d.refs, ref)
}

// Forget drops a draft the platform refused.
func (d *Drafts) Forget(draftID string) {
	if d == nil || draftID == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := d.refs[:0]
	for _, r := range d.refs {
		if r.DraftID != draftID {
			kept = append(kept, r)
		}
	}
	d.refs = kept
}

// Refs returns a copy of the known drafts.
func (d *Drafts) Refs() []DraftRef {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.refs) == 0 {
		return nil
	}
	return append([]DraftRef{}, d.refs...)
}

func (d *Drafts) forTarget(t api.ChangeTarget) string {
	if t.PageID != "" {
		return d.ForPage(t.PageID)
	}
	return d.ForSlug(t.SpaceID, t.Slug)
}

func (d *Drafts) rememberChange(t api.ChangeTarget, c *api.Change) {
	if c == nil || c.DraftID == "" {
		return
	}
	d.Remember(DraftRef{PageID: firstOf(c.Page.ID, t.PageID), SpaceID: t.SpaceID, Slug: firstOf(c.Page.Slug, t.Slug), DraftID: c.DraftID, ProposalID: c.ProposalID, ReviewURL: c.ReviewURL})
}

// DraftOf finds the draft of a page in refs by page id, else by slug (in spaceID when given).
func DraftOf(refs []DraftRef, pageID, spaceID, slug string) string {
	return RefOf(refs, pageID, spaceID, slug).DraftID
}

// RefOf finds the draft ref of a page in refs by page id, else by slug (in spaceID when given); the zero ref when none matches.
func RefOf(refs []DraftRef, pageID, spaceID, slug string) DraftRef {
	if pageID != "" {
		for _, r := range refs {
			if r.PageID == pageID {
				return r
			}
		}
	}
	if slug == "" {
		return DraftRef{}
	}
	for _, r := range refs {
		if r.Slug == slug && (spaceID == "" || r.SpaceID == "" || r.SpaceID == spaceID) {
			return r
		}
	}
	return DraftRef{}
}

type draftReader struct {
	API
	drafts *Drafts
}

// DraftReads wraps a client so draft reads of a page name the draft this run writes to.
func DraftReads(c API, d *Drafts) API {
	if c == nil || d == nil {
		return c
	}
	return &draftReader{API: c, drafts: d}
}

func draftRead(q api.PageQuery) bool {
	return q.State == "draft" && q.Language == "" && q.DraftID == ""
}

func (r *draftReader) Page(ctx context.Context, pageID string, q api.PageQuery) (*api.PageContent, error) {
	if draftRead(q) {
		q.DraftID = r.drafts.ForPage(pageID)
	}
	pc, err := r.API.Page(ctx, pageID, q)
	if err != nil && q.DraftID != "" && api.DraftRefused(err) {
		r.drafts.Forget(q.DraftID)
		q.DraftID = ""
		return r.API.Page(ctx, pageID, q)
	}
	return pc, err
}

func (r *draftReader) PageBySlug(ctx context.Context, spaceID, slug string, q api.PageQuery) (*api.PageContent, error) {
	if draftRead(q) {
		q.DraftID = r.drafts.ForSlug(spaceID, slug)
	}
	pc, err := r.API.PageBySlug(ctx, spaceID, slug, q)
	if err != nil && q.DraftID != "" && api.DraftRefused(err) {
		r.drafts.Forget(q.DraftID)
		q.DraftID = ""
		return r.API.PageBySlug(ctx, spaceID, slug, q)
	}
	return pc, err
}
