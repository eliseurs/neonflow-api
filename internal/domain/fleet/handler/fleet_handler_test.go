package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"neonflow-api/internal/domain/fleet"
)

type fakeService struct{ err error }

func (f fakeService) List(context.Context) ([]fleet.Vehicle, error) {
	return []fleet.Vehicle{{ID: "v1"}}, f.err
}

func (f fakeService) Get(_ context.Context, id string) (fleet.Vehicle, error) {
	return fleet.Vehicle{ID: id}, f.err
}

func (f fakeService) Create(_ context.Context, r fleet.VehicleRequest, _ fleet.Actor) (fleet.Vehicle, error) {
	return fleet.Vehicle{ID: "new", Plate: r.Plate}, f.err
}

func (f fakeService) Update(_ context.Context, id string, r fleet.VehicleRequest, _ fleet.Actor) (fleet.Vehicle, error) {
	return fleet.Vehicle{ID: id, Plate: r.Plate}, f.err
}

func (f fakeService) SetListing(_ context.Context, id string, r fleet.ListingRequest, by fleet.Actor) (fleet.Vehicle, error) {
	return fleet.Vehicle{ID: id, ListingStatus: r.Status, Owner: by.Role}, f.err
}

func (f fakeService) ListingEvents(context.Context, string) ([]fleet.ListingEvent, error) {
	return []fleet.ListingEvent{{ToStatus: "aprovado", Reason: "ok"}}, f.err
}

func (f fakeService) Comparison(context.Context) ([]fleet.Stats, error) {
	return []fleet.Stats{{VehicleID: "v1", Bookings: 3}}, f.err
}

func (f fakeService) VehicleStats(_ context.Context, id string) (fleet.Stats, error) {
	return fleet.Stats{VehicleID: id}, f.err
}

type nopLog struct{}

func (nopLog) Error(string, ...any) {}

func do(svc fleet.Service, method, path, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	h := NewFleetHandler(svc, nopLog{})
	r := gin.New()
	r.GET("/vehicles", h.List)
	r.GET("/vehicles/stats", h.Comparison)
	r.GET("/vehicles/:id/stats", h.Stats)
	r.GET("/vehicles/:id", h.Get)
	r.POST("/vehicles", h.Create)
	r.PUT("/vehicles/:id", h.Update)
	r.POST("/vehicles/:id/listing", func(c *gin.Context) { c.Set("role", "admin"); h.SetListing(c) })
	r.GET("/vehicles/:id/listing-events", h.ListingEvents)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestFleetHandler(t *testing.T) {
	body := `{"plate":"TST1A23"}`
	cases := []struct {
		name   string
		err    error
		method string
		path   string
		body   string
		status int
		want   string
	}{
		{"list", nil, http.MethodGet, "/vehicles", "", http.StatusOK, `"id":"v1"`},
		{"comparativo", nil, http.MethodGet, "/vehicles/stats", "", http.StatusOK, `"bookings":3`},
		{"desempenho", nil, http.MethodGet, "/vehicles/v7/stats", "", http.StatusOK, `"vehicle_id":"v7"`},
		{"desempenho sem carro", fleet.ErrVehicleNotFound, http.MethodGet, "/vehicles/x/stats", "", http.StatusNotFound, "veículo não encontrado"},
		{"comparativo com erro", errors.New("db"), http.MethodGet, "/vehicles/stats", "", http.StatusInternalServerError, "erro interno"},
		{"ficha inválida", fleet.ErrInvalidFuel, http.MethodPost, "/vehicles", body, http.StatusBadRequest, "combustível inválido"},
		{"get", nil, http.MethodGet, "/vehicles/v9", "", http.StatusOK, `"id":"v9"`},
		{"create", nil, http.MethodPost, "/vehicles", body, http.StatusCreated, `"plate":"TST1A23"`},
		{"update", nil, http.MethodPut, "/vehicles/v1", body, http.StatusOK, `"id":"v1"`},
		{"create json inválido", nil, http.MethodPost, "/vehicles", `{`, http.StatusBadRequest, "corpo da requisição inválido"},
		{"update json inválido", nil, http.MethodPut, "/vehicles/v1", `[`, http.StatusBadRequest, "corpo da requisição inválido"},
		{"não encontrado", fleet.ErrVehicleNotFound, http.MethodGet, "/vehicles/x", "", http.StatusNotFound, "veículo não encontrado"},
		{"placa repetida", fleet.ErrPlateTaken, http.MethodPost, "/vehicles", body, http.StatusConflict, "placa já cadastrada"},
		{"validação", fleet.ErrInvalidDailyRate, http.MethodPut, "/vehicles/v1", body, http.StatusBadRequest, "diária deve ser maior"},
		{"plano de km", fleet.ErrKmPlanIncomplete, http.MethodPost, "/vehicles", body, http.StatusBadRequest, "exige o limite"},
		{"proprietário", fleet.ErrOwnerPartnerNotFound, http.MethodPut, "/vehicles/v1", body, http.StatusBadRequest, "parceiro proprietário"},
		{"erro interno", errors.New("db"), http.MethodGet, "/vehicles", "", http.StatusInternalServerError, "erro interno"},
		{"situação", nil, http.MethodPost, "/vehicles/v1/listing", `{"status":"aprovado"}`, http.StatusOK, `"owner":"admin"`},
		{"situação json inválido", nil, http.MethodPost, "/vehicles/v1/listing", `{`, http.StatusBadRequest, "corpo da requisição inválido"},
		{"situação sem permissão", fleet.ErrListingForbidden, http.MethodPost, "/vehicles/v1/listing", `{}`, http.StatusForbidden, "só o administrador"},
		{"situação repetida", fleet.ErrListingUnchanged, http.MethodPost, "/vehicles/v1/listing", `{}`, http.StatusConflict, "já está nessa situação"},
		{"situação sem motivo", fleet.ErrListingReasonRequired, http.MethodPost, "/vehicles/v1/listing", `{}`, http.StatusBadRequest, "informe o motivo"},
		{"histórico", nil, http.MethodGet, "/vehicles/v1/listing-events", "", http.StatusOK, `"to_status":"aprovado"`},
		{"histórico sem carro", fleet.ErrVehicleNotFound, http.MethodGet, "/vehicles/x/listing-events", "", http.StatusNotFound, "veículo não encontrado"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := do(fakeService{err: tc.err}, tc.method, tc.path, tc.body)
			assert.Equal(t, tc.status, w.Code)
			assert.Contains(t, w.Body.String(), tc.want)
		})
	}
}
