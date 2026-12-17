package portal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A print job ends at delivered. The status stream must send that final
// status and then close, like it does for completed and failed jobs, instead
// of polling until the browser disconnects.
func TestHandleJobStatusStream_DeliveredPrintJobClosesStream(t *testing.T) {
	db := setupTestDB(t)
	ps := newTestPortalServer(t, db)
	consumerID := seedParticipant(t, db, "stream_delivered@test.com", "pass1234")
	providerID := seedParticipant(t, db, "stream_delivered_prov@test.com", "pass1234")
	nodeID := seedNode(t, db, providerID, "online", "A", "US")

	var jobID string
	if err := db.Pool.QueryRow(context.Background(),
		`INSERT INTO jobs (participant_id, node_id, workload_type, status, picked_up_at, delivered_at, completed_at, amount_cents)
		 VALUES ($1, $2, 'print_traditional'::workload_type, 'delivered'::job_status, NOW(), NOW(), NOW(), 1000)
		 RETURNING id`,
		consumerID, nodeID,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed job: %v", err)
	}

	// The stream polls every 2s; allow several polls before giving up.
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	r := httptest.NewRequest(http.MethodGet, "/consumer/job/"+jobID+"/status-stream", nil).WithContext(ctx)
	r.SetPathValue("id", jobID)
	r = withClaims(r, SessionClaims{UserID: consumerID, Email: "stream_delivered@test.com"})
	w := httptest.NewRecorder()
	ps.handleJobStatusStream(w, r)

	if ctx.Err() != nil {
		t.Fatalf("stream stayed open until the request deadline; body:\n%s", w.Body.String())
	}
	body := w.Body.String()
	if got := strings.Count(body, "data: "); got != 1 {
		t.Fatalf("events = %d, want exactly one final event; body:\n%s", got, body)
	}
	if !strings.Contains(body, `"status":"delivered"`) {
		t.Fatalf("final event does not report delivered; body:\n%s", body)
	}
}

func TestJobStatusStreamDone(t *testing.T) {
	for status, want := range map[string]bool{
		"completed": true, "failed": true, "delivered": true,
		"scheduled": false, "running": false, "awaiting_pickup": false, "picked_up": false,
	} {
		if got := jobStatusStreamDone(status); got != want {
			t.Errorf("jobStatusStreamDone(%q) = %v, want %v", status, got, want)
		}
	}
}

// The status page's listener must stop on the same statuses as the stream,
// or the browser reconnects after the server closes a delivered job's stream.
func TestConsumerJobStatusPageClosesStreamOnDelivered(t *testing.T) {
	db := setupTestDB(t)
	ps := newTestPortalServer(t, db)
	consumerID := seedParticipant(t, db, "page_delivered@test.com", "pass1234")
	var jobID string
	if err := db.Pool.QueryRow(context.Background(),
		`INSERT INTO jobs (participant_id, workload_type, status, picked_up_at, amount_cents)
		 VALUES ($1, 'print_traditional'::workload_type, 'picked_up'::job_status, NOW(), 1000)
		 RETURNING id`,
		consumerID,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed job: %v", err)
	}
	r := authenticatedRequest(t, ps.sm, http.MethodGet, "/consumer/job/"+jobID, consumerID, "page_delivered@test.com")
	w := httptest.NewRecorder()
	ps.srv.Handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status page: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `d.status === 'delivered'`) {
		t.Fatalf("status page listener does not close on delivered:\n%s", w.Body.String())
	}
}
