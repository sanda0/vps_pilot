package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

// fakeServiceAgents has node 1 connected with the given features.
type fakeServiceAgents struct{ features []string }

func (f fakeServiceAgents) Get(nodeID int64) (*tcpserver.ConnContext, bool) {
	if nodeID != 1 || f.features == nil {
		return nil, false
	}
	return &tcpserver.ConnContext{NodeID: 1, Features: f.features}, true
}

// newServiceTestServer has node 1 with nginx running and worker failed,
// and node 2 with nginx too.
func newServiceTestServer(t *testing.T, agents fakeServiceAgents) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	if _, err := op.Exec(`INSERT INTO nodes (id, name) VALUES (1, 'web'), (2, 'db')`); err != nil {
		t.Fatal(err)
	}
	repo := db.NewRepo(op, ts)
	ctx := context.Background()
	for _, s := range []db.UpsertNodeServiceParams{
		{NodeID: 1, Name: "nginx.service", Description: "web", LoadState: "loaded", ActiveState: "active",
			SubState: "running", Since: sql.NullInt64{Int64: 1792915200, Valid: true}, Restarts: 1,
			Memory: sql.NullInt64{Int64: 4096, Valid: true}, CpuPercent: sql.NullFloat64{Float64: 0.4, Valid: true}},
		{NodeID: 1, Name: "worker.service", LoadState: "loaded", ActiveState: "failed", SubState: "failed", Restarts: 5},
		{NodeID: 2, Name: "nginx.service", LoadState: "loaded", ActiveState: "active", SubState: "running"},
	} {
		if err := repo.Queries.UpsertNodeService(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	h := NewServiceHandler(services.NewServiceService(ctx, repo, agents))
	r := gin.New()
	r.GET("/nodes/:id/services", h.List)
	r.PUT("/nodes/:id/services/:name/star", h.Star)
	return r
}

func TestServicesAPI(t *testing.T) {
	r := newServiceTestServer(t, fakeServiceAgents{features: []string{tcpserver.FeatureServices}})
	w := do(r, "GET", "/nodes/1/services", "")
	body := w.Body.String()
	if w.Code != http.StatusOK ||
		!strings.Contains(body, `{"name":"nginx.service","description":"web","load_state":"loaded","active_state":"active","sub_state":"running","since":1792915200,"restarts":1,"memory":4096,"cpu_percent":0.4,"starred":false,"present":true,`) ||
		!strings.Contains(body, `"name":"worker.service","description":"","load_state":"loaded","active_state":"failed","sub_state":"failed","since":null,"restarts":5,"memory":null,"cpu_percent":null`) ||
		!strings.HasSuffix(body, `],"online":true,"supported":true}`) || strings.Count(body, `"name"`) != 2 {
		t.Fatalf("list: %d %s", w.Code, body)
	}

	for _, tc := range []struct {
		path, body string
		want       int
	}{
		{"/nodes/1/services/worker.service/star", `{"starred":true}`, http.StatusOK},
		{"/nodes/1/services/missing.service/star", `{"starred":true}`, http.StatusNotFound},
		{"/nodes/9/services/nginx.service/star", `{"starred":true}`, http.StatusNotFound},
		{"/nodes/1/services/worker.service/star", `{}`, http.StatusBadRequest},
		{"/nodes/x/services/worker.service/star", `{"starred":true}`, http.StatusBadRequest},
	} {
		if w := do(r, "PUT", tc.path, tc.body); w.Code != tc.want {
			t.Errorf("PUT %s %s: %d %s", tc.path, tc.body, w.Code, w.Body)
		}
	}
	if body := do(r, "GET", "/nodes/1/services", "").Body.String(); !strings.Contains(body, `"name":"worker.service"`) ||
		!strings.Contains(body, `"cpu_percent":null,"starred":true`) {
		t.Fatalf("not starred: %s", body)
	}
	// Starring is per node.
	if body := do(r, "GET", "/nodes/2/services", "").Body.String(); strings.Contains(body, `"starred":true`) {
		t.Fatalf("node 2: %s", body)
	}
	do(r, "PUT", "/nodes/1/services/worker.service/star", `{"starred":false}`)
	if body := do(r, "GET", "/nodes/1/services", "").Body.String(); strings.Contains(body, `"starred":true`) {
		t.Fatalf("still starred: %s", body)
	}
	if w := do(r, "GET", "/nodes/9/services", ""); w.Code != http.StatusNotFound {
		t.Fatalf("unknown node: %d", w.Code)
	}
}

func TestServicesAPIReportsSupport(t *testing.T) {
	for _, tc := range []struct {
		agents fakeServiceAgents
		want   string
	}{
		{fakeServiceAgents{features: []string{tcpserver.FeatureCron}}, `"online":true,"supported":false}`},
		{fakeServiceAgents{}, `"online":false,"supported":null}`},
	} {
		r := newServiceTestServer(t, tc.agents)
		// Offline nodes keep their last reported services.
		if body := do(r, "GET", "/nodes/1/services", "").Body.String(); !strings.HasSuffix(body, tc.want) ||
			!strings.Contains(body, `"name":"nginx.service"`) {
			t.Errorf("%v: %s", tc.agents.features, body)
		}
	}
}
