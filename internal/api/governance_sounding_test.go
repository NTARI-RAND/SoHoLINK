package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/sounding"
)

type soundingOperatorFixture map[string]int

func (s soundingOperatorFixture) Operators(context.Context) ([]string, error) {
	return []string{"cloudy", "fruitful"}, nil
}

func (s soundingOperatorFixture) Totals(_ context.Context, operatorID, _ string) (sounding.Totals, error) {
	if operatorID != "" {
		return sounding.Totals{Jobs: s[operatorID]}, nil
	}
	total := 0
	for _, jobs := range s {
		total += jobs
	}
	return sounding.Totals{Jobs: total}, nil
}

func (soundingOperatorFixture) JobShapeDistribution(context.Context, string, string) ([]sounding.RungCount, error) {
	return nil, nil
}

func (soundingOperatorFixture) CongestusSeries(context.Context, string, string, string) ([]sounding.CongestusBucket, error) {
	return nil, nil
}

func (soundingOperatorFixture) RejectionsByReason(context.Context, string, string, string) ([]sounding.RejectionCell, error) {
	return nil, nil
}

func (soundingOperatorFixture) CapacityVsDemand(context.Context, string, string, string) ([]sounding.LevelBucket, error) {
	return nil, nil
}

func (soundingOperatorFixture) LoadLadderReader(context.Context) (sounding.Ladder, error) {
	return sounding.Ladder{}, nil
}

func TestGovernanceSoundingOperatorSelection(t *testing.T) {
	g := newTestGovServer(t, &fakeGovRepo{}, nil)
	g.ConfigureSounding(soundingOperatorFixture{"cloudy": 2, "fruitful": 1})
	if err := g.ConfigureConsole(nil, "../../web/templates"); err != nil {
		t.Fatalf("ConfigureConsole: %v", err)
	}
	handler := govMux(g)

	for _, tc := range []struct {
		name   string
		query  string
		status int
		text   []string
	}{
		{
			name: "unknown operator", query: "?operator=removed", status: http.StatusNotFound,
			text: []string{"unknown operator"},
		},
		{
			name: "known operator", query: "?operator=cloudy", status: http.StatusOK,
			text: []string{`<option value="cloudy" selected>cloudy</option>`, "<strong>cloudy</strong>", `<div class="stat-value">2</div>`},
		},
		{
			name: "aggregate", status: http.StatusOK,
			text: []string{`<option value="" selected>All operators (aggregate)</option>`, "<strong>All operators (aggregate)</strong>", `<div class="stat-value">3</div>`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := getGov(handler, "/admin/sounding"+tc.query)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			for _, want := range tc.text {
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("response missing %q", want)
				}
			}
		})
	}
}
