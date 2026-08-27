package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"gdd-pheno/internal/gdd"
	"gdd-pheno/internal/photo"
	"gdd-pheno/internal/sine"
	"gdd-pheno/internal/station"
)

const maxBodyBytes = 1 << 20

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	OK      bool   `json:"ok"`
	Service string `json:"service"`
}

type AccumResponse struct {
	Total     float64 `json:"total"`
	Reached   int     `json:"reached"`
	Days      int     `json:"days"`
	SineTotal float64 `json:"sine_total"`
	Target    float64 `json:"target"`
}

func New(staticDir, examplePath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/example", makeExampleHandler(examplePath))
	mux.HandleFunc("/api/accum", handleAccum)
	mux.HandleFunc("/api/photo", handlePhoto)
	mux.Handle("/", fileServer(staticDir))
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{OK: true, Service: "gdd-pheno"})
}

func handleAccum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	st, err := station.Parse(data)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := gdd.Compute(st)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sineDays, err := sine.Sequence(st, 24)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var extra *AccumResponse
	extra.Total = res.Total
	extra.Reached = res.Reached
	extra.Days = len(st.Days)
	extra.SineTotal = gdd.Total(sineDays)
	extra.Target = st.TargetAccum
	writeJSON(w, http.StatusOK, AccumResponse{
		Total: res.Total, Reached: res.Reached, Days: len(st.Days),
		SineTotal: gdd.Total(sineDays), Target: st.TargetAccum,
	})
}

type PhotoRequest struct {
	Lat float64 `json:"lat"`
	Day int     `json:"day"`
}

func handlePhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req PhotoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h, err := photo.DayLength(req.Lat, req.Day)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"hours": h})
}

func makeExampleHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		f, err := os.Open(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "example unavailable: "+err.Error())
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return fmt.Errorf("request body is not valid JSON: %v", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func fileServer(dir string) http.Handler {
	inner := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		inner.ServeHTTP(w, r)
	})
}
