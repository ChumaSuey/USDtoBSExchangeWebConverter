package rates

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const dolaresFixture = `[
  {
    "moneda": "USD",
    "fuente": "oficial",
    "nombre": "Dólar",
    "compra": null,
    "venta": null,
    "promedio": 886.2271,
    "fechaActualizacion": "2026-10-23T00:00:00-04:00"
  },
  {
    "moneda": "USD",
    "fuente": "paralelo",
    "nombre": "Paralelo",
    "compra": null,
    "venta": null,
    "promedio": 1003.61365,
    "fechaActualizacion": "2026-10-26T21:01:05.196Z"
  }
]`

const eurosFixture = `[
  {
    "moneda": "EUR",
    "fuente": "oficial",
    "nombre": "Euro",
    "compra": null,
    "venta": null,
    "promedio": 993.08836371,
    "fechaActualizacion": "2026-10-23T00:00:00-04:00"
  }
]`

func newDolarAPIServer(t *testing.T, dollars, euros payload) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/dolares", func(w http.ResponseWriter, _ *http.Request) {
		if dollars.status != 0 {
			w.WriteHeader(dollars.status)
		}
		io.WriteString(w, dollars.body)
	})
	mux.HandleFunc("/euros", func(w http.ResponseWriter, _ *http.Request) {
		if euros.status != 0 {
			w.WriteHeader(euros.status)
		}
		io.WriteString(w, euros.body)
	})
	return httptest.NewServer(mux)
}

type payload struct {
	status int
	body   string
}

func TestDolarAPIFetchMapsOfficialAndParallelRates(t *testing.T) {
	server := newDolarAPIServer(t,
		payload{body: dolaresFixture},
		payload{body: eurosFixture},
	)
	defer server.Close()

	provider := &DolarAPI{BaseURL: server.URL, Client: server.Client()}
	rates, err := provider.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(rates) != 3 {
		t.Fatalf("len(rates) = %d, want 3", len(rates))
	}

	byID := make(map[string]Rate, len(rates))
	for _, rate := range rates {
		byID[rate.ID] = rate
	}

	usd := byID["usd_bcv"]
	if usd.Value != 886.2271 {
		t.Errorf("usd_bcv.Value = %v, want 886.2271", usd.Value)
	}
	if usd.Source != "BCV" || usd.Kind != KindOfficial {
		t.Errorf("usd_bcv source/kind = %q/%q", usd.Source, usd.Kind)
	}
	if usd.EffectiveDate != "2026-10-23" {
		t.Errorf("usd_bcv.EffectiveDate = %q, want 2026-10-23", usd.EffectiveDate)
	}

	parallel := byID["usd_paralelo"]
	if parallel.Kind != KindMarket || parallel.Source != "Paralelo" {
		t.Errorf("usd_paralelo source/kind = %q/%q", parallel.Source, parallel.Kind)
	}
	if parallel.EffectiveDate != "" {
		t.Errorf("usd_paralelo.EffectiveDate = %q, want empty", parallel.EffectiveDate)
	}
	wantUpdated := time.Date(2026, 10, 26, 21, 1, 5, 196000000, time.UTC)
	if !parallel.UpdatedAt.Equal(wantUpdated) {
		t.Errorf("usd_paralelo.UpdatedAt = %v, want %v", parallel.UpdatedAt, wantUpdated)
	}

	if _, ok := byID["eur_bcv"]; !ok {
		t.Error("eur_bcv missing")
	}
}

func TestDolarAPIFetchToleratesPartialFailure(t *testing.T) {
	server := newDolarAPIServer(t,
		payload{body: dolaresFixture},
		payload{status: http.StatusInternalServerError, body: "nope"},
	)
	defer server.Close()

	provider := &DolarAPI{BaseURL: server.URL, Client: server.Client()}
	rates, err := provider.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(rates) != 2 {
		t.Fatalf("len(rates) = %d, want 2 USD rates", len(rates))
	}
}

func TestDolarAPIFetchSkipsInvalidEntries(t *testing.T) {
	body := `[
	  {"moneda":"USD","fuente":"oficial","promedio":0,"fechaActualizacion":"2026-10-23T00:00:00-04:00"},
	  {"moneda":"USD","fuente":"oficial","promedio":null,"fechaActualizacion":"2026-10-23T00:00:00-04:00"},
	  {"moneda":"USD","fuente":"otro","promedio":10,"fechaActualizacion":"2026-10-23T00:00:00-04:00"},
	  {"moneda":"USD","fuente":"oficial","promedio":500,"fechaActualizacion":"2026-10-23T00:00:00-04:00"}
	]`
	server := newDolarAPIServer(t,
		payload{body: body},
		payload{body: `[]`},
	)
	defer server.Close()

	provider := &DolarAPI{BaseURL: server.URL, Client: server.Client()}
	rates, err := provider.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(rates) != 1 {
		t.Fatalf("len(rates) = %d, want 1", len(rates))
	}
	if rates[0].Value != 500 {
		t.Errorf("Value = %v, want 500", rates[0].Value)
	}
}

func TestDolarAPIFetchFailsWhenBothEndpointsFail(t *testing.T) {
	server := newDolarAPIServer(t,
		payload{status: http.StatusBadGateway, body: "bad"},
		payload{status: http.StatusBadGateway, body: "bad"},
	)
	defer server.Close()

	provider := &DolarAPI{BaseURL: server.URL, Client: server.Client()}
	if _, err := provider.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch() error = nil, want error")
	}
}

func TestDolarAPIFetchHandlesMalformedJSON(t *testing.T) {
	server := newDolarAPIServer(t,
		payload{body: `{"not":"an array"}`},
		payload{body: `[]`},
	)
	defer server.Close()

	provider := &DolarAPI{BaseURL: server.URL, Client: server.Client()}
	if _, err := provider.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch() error = nil, want error")
	} else if !strings.Contains(err.Error(), "no usable rates") {
		t.Errorf("error = %q, want mention of no usable rates", err)
	}
}
