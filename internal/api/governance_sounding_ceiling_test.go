package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/notify"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/sounding"
)

type soundingCeilingFixture struct {
	buckets []sounding.CongestusBucket
}

func (f soundingCeilingFixture) Operators(context.Context) ([]string, error) {
	return nil, nil
}

func (f soundingCeilingFixture) Totals(context.Context, string, string) (sounding.Totals, error) {
	var totals sounding.Totals
	for _, bucket := range f.buckets {
		totals.Jobs += bucket.Total
		totals.AgainstCeiling += bucket.AgainstCeiling
	}
	return totals, nil
}

func (f soundingCeilingFixture) JobShapeDistribution(ctx context.Context, operator, window string) ([]sounding.RungCount, error) {
	totals, _ := f.Totals(ctx, operator, window)
	if totals.Jobs == 0 {
		return nil, nil
	}
	return []sounding.RungCount{{Count: totals.Jobs}}, nil
}

func (f soundingCeilingFixture) CongestusSeries(context.Context, string, string, string) ([]sounding.CongestusBucket, error) {
	return f.buckets, nil
}

func (f soundingCeilingFixture) RejectionsByReason(context.Context, string, string, string) ([]sounding.RejectionCell, error) {
	return nil, nil
}

func (f soundingCeilingFixture) CapacityVsDemand(context.Context, string, string, string) ([]sounding.LevelBucket, error) {
	return nil, nil
}

func (f soundingCeilingFixture) LoadLadderReader(context.Context) (sounding.Ladder, error) {
	return sounding.Ladder{}, nil
}

func TestGovernanceSoundingCeilingChart(t *testing.T) {
	day := time.Now().UTC().AddDate(0, 0, -1).Truncate(24 * time.Hour)
	for _, tc := range []struct {
		name    string
		buckets []sounding.CongestusBucket
		want    string
		row     string
		empty   bool
	}{
		{
			name:    "three jobs below ceiling",
			buckets: []sounding.CongestusBucket{{Bucket: day, Total: 3}},
			want:    `class="chart-ylab">0</text>`,
			row:     `<td class="num">3</td><td class="num">0</td>`,
		},
		{
			name:  "no jobs",
			want:  "No data in this window.",
			empty: true,
		},
		{
			name:    "one ceiling hit",
			buckets: []sounding.CongestusBucket{{Bucket: day, Total: 3, AgainstCeiling: 1}},
			want:    "<title>" + day.Format("01/02") + ": 1</title>",
			row:     `<td class="num">3</td><td class="num">1</td>`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestGovServer(t, &fakeGovRepo{}, notify.NewLogNotifier())
			if err := g.ConfigureConsole(sampleGovRead(), "../../web/templates"); err != nil {
				t.Fatal(err)
			}
			g.ConfigureSounding(soundingCeilingFixture{buckets: tc.buckets})

			rec := getGov(govMux(g), "/admin/sounding")
			if rec.Code != http.StatusOK {
				t.Fatalf("GET /admin/sounding = %d, want 200", rec.Code)
			}
			_, rest, found := strings.Cut(rec.Body.String(), "Jobs against the top ceiling over time")
			if !found {
				t.Fatal("ceiling chart section missing")
			}
			section, _, found := strings.Cut(rest, "Rejections by reason over time")
			if !found {
				t.Fatal("end of ceiling chart section missing")
			}
			if !strings.Contains(section, tc.want) {
				t.Errorf("ceiling chart missing %q", tc.want)
			}
			if hasChart := strings.Contains(section, `class="chart-svg"`); hasChart == tc.empty {
				t.Errorf("ceiling SVG rendered = %t, want %t", hasChart, !tc.empty)
			}
			if !tc.empty && strings.Contains(section, "No data in this window.") {
				t.Error("ceiling chart incorrectly reports no data")
			}
			if tc.row != "" && !strings.Contains(section, "<td>"+day.Format("01/02")+"</td>"+tc.row) {
				t.Errorf("ceiling table missing counts %s for %s", tc.row, day.Format("01/02"))
			}
		})
	}
}
