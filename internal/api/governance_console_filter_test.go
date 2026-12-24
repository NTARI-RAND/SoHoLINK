package api

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/operator"
)

var (
	queueRowID     = regexp.MustCompile(`<td><code[^>]*>([^<]+)</code></td>`)
	queueStatValue = regexp.MustCompile(`<div class="stat-value[^>]*>(\d+)</div>`)
	queueSelected  = regexp.MustCompile(`<a href="([^"]+)"[^>]* aria-current="page"`)
)

// submatches returns the first capture group of every match of re in body.
func submatches(re *regexp.Regexp, body string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

// TestAdminConsole_OperatorQueueStateFilter checks that each review state can be
// opened directly by URL, lists only its own operators in queue order, and
// leaves the headline counts covering every operator.
func TestAdminConsole_OperatorQueueStateFilter(t *testing.T) {
	read := &fakeConsoleGovRepo{
		summaries: []operator.OperatorSummary{
			{ID: "op-revoked-active", Status: "revoked", OnboardingState: "active", ConformancePassed: true},
			{ID: "op-ready", Status: "active", OnboardingState: "verified", ConformancePassed: true, ReadyToActivate: true},
			{ID: "op-pending", Status: "active", OnboardingState: "pending_verification"},
			{ID: "op-active", Status: "active", OnboardingState: "active", ConformancePassed: true},
			{ID: "op-verified", Status: "active", OnboardingState: "verified"},
			{ID: "op-revoked-pending", Status: "revoked", OnboardingState: "pending_verification"},
		},
		counts: operator.OperatorStatusCounts{
			Pending: 1, Verified: 2, VerifiedPassed: 1, Active: 1, Revoked: 2, Total: 6,
		},
	}
	h := newConsoleGovServer(t, read, nil)

	all := []string{"op-revoked-active", "op-ready", "op-pending", "op-active", "op-verified", "op-revoked-pending"}
	cases := []struct {
		path     string
		selected string
		want     []string
	}{
		{"/admin/operators", "/admin/operators", all},
		{"/admin/operators?state=", "/admin/operators", all},
		{"/admin/operators?state=pending", "/admin/operators?state=pending", []string{"op-pending"}},
		{"/admin/operators?state=verified", "/admin/operators?state=verified", []string{"op-ready", "op-verified"}},
		{"/admin/operators?state=ready", "/admin/operators?state=ready", []string{"op-ready"}},
		{"/admin/operators?state=active", "/admin/operators?state=active", []string{"op-active"}},
		{"/admin/operators?state=revoked", "/admin/operators?state=revoked", []string{"op-revoked-active", "op-revoked-pending"}},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			rec := getGov(h, c.path)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, want 200", rec.Code)
			}
			body := rec.Body.String()
			if got := submatches(queueRowID, body); !slices.Equal(got, c.want) {
				t.Errorf("rows = %v, want %v", got, c.want)
			}
			// Total, Active, Pending, Revoked.
			if got, want := submatches(queueStatValue, body), []string{"6", "1", "1", "2"}; !slices.Equal(got, want) {
				t.Errorf("headline counts = %v, want %v", got, want)
			}
			if got := submatches(queueSelected, body); !slices.Equal(got, []string{c.selected}) {
				t.Errorf("selected filter = %v, want %s", got, c.selected)
			}
			for _, link := range cases {
				if !strings.Contains(body, `<a href="`+link.selected+`"`) {
					t.Errorf("page has no link to %s", link.selected)
				}
			}
		})
	}
}

// An unrecognized state must not fall back to the full queue, which would look
// like a filtered result.
func TestAdminConsole_OperatorQueueRejectsUnknownState(t *testing.T) {
	rec := getGov(newConsoleGovServer(t, sampleGovRead(), nil), "/admin/operators?state=suspended")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", rec.Code)
	}
}

// An empty filter result must not claim that no operators are enrolled.
func TestAdminConsole_OperatorQueueEmptyStates(t *testing.T) {
	const noneEnrolled, noneInState = "No operators enrolled yet.", "No operators in this state."

	body := getGov(newConsoleGovServer(t, sampleGovRead(), nil), "/admin/operators?state=revoked").Body.String()
	if !strings.Contains(body, noneInState) || strings.Contains(body, noneEnrolled) {
		t.Errorf("empty filter result does not show only %q", noneInState)
	}

	body = getGov(newConsoleGovServer(t, &fakeConsoleGovRepo{}, nil), "/admin/operators").Body.String()
	if !strings.Contains(body, noneEnrolled) {
		t.Errorf("empty registry does not show %q", noneEnrolled)
	}
}
