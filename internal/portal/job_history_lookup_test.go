package portal

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestJobHistoryFindsJobByID checks that a copied job ID resolves within the
// owner's history only, and that it narrows the other filters rather than
// replacing them.
func TestJobHistoryFindsJobByID(t *testing.T) {
	db := setupTestDB(t)
	ps := newTestPortalServer(t, db)
	owner := seedParticipant(t, db, "lookup-owner@test.com", "password")
	other := seedParticipant(t, db, "lookup-other@test.com", "password")
	stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// More than a page of newer jobs, so the target is not on the first page.
	target := seedHistoryJob(t, db, owner, "completed", "batch_compute", stamp)
	for i := 1; i <= jobHistoryPageSize+1; i++ {
		seedHistoryJob(t, db, owner, "failed", "ai_inference", stamp.Add(time.Duration(i)*time.Minute))
	}
	foreign := seedHistoryJob(t, db, other, "completed", "batch_compute", stamp)
	const missing = "00000000-0000-4000-8000-000000000001"

	for _, tc := range []struct {
		name, query string
		want        []string
	}{
		{"owned job beyond the first page", "?job_id=" + target, []string{target}},
		{"pasted with spaces and capitals", "?job_id=%20" + strings.ToUpper(target) + "%20", []string{target}},
		{"matching filters", "?job_id=" + target + "&status=completed&workload_type=batch_compute", []string{target}},
		{"different status", "?job_id=" + target + "&status=failed", []string{}},
		{"different workload", "?job_id=" + target + "&workload_type=ai_inference", []string{}},
		{"another member's job", "?job_id=" + foreign, []string{}},
		{"another member's job with their ID supplied", "?job_id=" + foreign + "&participant_id=" + other, []string{}},
		{"unknown job", "?job_id=" + missing, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := historyPage(t, ps, owner, "/consumer/jobs"+tc.query)
			if page.Code != http.StatusOK {
				t.Fatalf("status %d: %s", page.Code, page.Body.String())
			}
			body := page.Body.String()
			if got := historyIDs(body); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if len(tc.want) == 0 && !strings.Contains(body, "No jobs match") {
				t.Error("missing empty state")
			}
			if nextHistoryPage(t, body) != "" {
				t.Error("a single-job lookup offers an older page")
			}
		})
	}

	// The page must not reveal that another member's job exists.
	foreignPage := historyPage(t, ps, owner, "/consumer/jobs?job_id="+foreign).Body.String()
	missingPage := historyPage(t, ps, owner, "/consumer/jobs?job_id="+missing).Body.String()
	if strings.ReplaceAll(foreignPage, foreign, missing) != missingPage {
		t.Error("another member's job and an unknown job produce different pages")
	}

	// The result's link opens the job.
	if page := historyPage(t, ps, owner, "/consumer/job/"+target); page.Code != http.StatusOK {
		t.Errorf("job link: status %d, want 200", page.Code)
	}
}

// A mistyped ID keeps the form usable, with the entry and filters intact.
func TestJobHistoryExplainsMalformedJobID(t *testing.T) {
	db := setupTestDB(t)
	ps := newTestPortalServer(t, db)
	owner := seedParticipant(t, db, "lookup-malformed@test.com", "password")
	job := seedHistoryJob(t, db, owner, "completed", "batch_compute", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	page := historyPage(t, ps, owner, "/consumer/jobs?status=completed&job_id="+job[:8])
	if page.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", page.Code)
	}
	if got := page.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type = %q, want HTML", got)
	}
	body := page.Body.String()
	for _, want := range []string{`value="` + job[:8] + `"`, `<option value="completed" selected>`, "not a full job ID"} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
	}
	if got := historyIDs(body); len(got) != 0 || strings.Contains(body, "No jobs match") {
		t.Errorf("malformed ID was treated as a search: jobs %v", got)
	}

	escaped := historyPage(t, ps, owner, "/consumer/jobs?job_id=%22%3E%3Cscript%3Ealert(1)%3C/script%3E")
	if strings.Contains(escaped.Body.String(), "<script>alert(1)") {
		t.Error("job ID entry is not escaped")
	}
}

// A lookup returns at most one job, so no page of it can have a cursor.
func TestJobHistoryRejectsCursorWithJobID(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	cursor := "eyJjcmVhdGVkX2F0IjoiMjAyNi0wMS0wMlQwMzowNDowNVoiLCJpZCI6IjAwMDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSJ9"
	r := withClaims(httptest.NewRequest(http.MethodGet, "/consumer/jobs?job_id="+id+"&cursor="+cursor, nil), SessionClaims{UserID: "history-owner"})
	w := httptest.NewRecorder()
	// No database: the request must fail before any history query.
	new(PortalServer).handleJobHistory(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", w.Code)
	}
}
