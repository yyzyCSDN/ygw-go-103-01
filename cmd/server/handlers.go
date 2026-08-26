package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/batch"
	"pharmacipsip/internal/cip"
	"pharmacipsip/internal/config"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
	"pharmacipsip/internal/sip"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

type router struct {
	cfg       *config.Config
	bus       *event.Bus
	valves    *valve.Manager
	interlock *valve.Interlock
	temp      *temp.Monitor
	records   *record.Recorder
	alarms    *alarm.Manager
	cip       *cip.CIP
	flow      *batch.Flow
	sip       *sip.Service
	gate      *sip.Gate
	journal   *valve.Journal
	mux       *http.ServeMux
}

func newRouter(
	cfg *config.Config,
	bus *event.Bus,
	valves *valve.Manager,
	interlock *valve.Interlock,
	tempMonitor *temp.Monitor,
	records *record.Recorder,
	alarmManager *alarm.Manager,
	cipUnit *cip.CIP,
	flow *batch.Flow,
	sipService *sip.Service,
	gate *sip.Gate,
	journal *valve.Journal,
) http.Handler {
	r := &router{
		cfg:       cfg,
		bus:       bus,
		valves:    valves,
		interlock: interlock,
		temp:      tempMonitor,
		records:   records,
		alarms:    alarmManager,
		cip:       cipUnit,
		flow:      flow,
		sip:       sipService,
		gate:      gate,
		journal:   journal,
		mux:       http.NewServeMux(),
	}
	r.mux.HandleFunc("GET /", r.handleIndex)
	r.mux.HandleFunc("GET /api/status", r.handleStatus)
	r.mux.HandleFunc("GET /api/valves", r.handleValves)
	r.mux.HandleFunc("POST /api/valves/block", r.handleBlockValve)
	r.mux.HandleFunc("GET /api/interlocks", r.handleInterlocks)
	r.mux.HandleFunc("GET /api/alarms", r.handleAlarms)
	r.mux.HandleFunc("GET /api/temp", r.handleTemp)
	r.mux.HandleFunc("GET /api/records", r.handleRecordList)
	r.mux.HandleFunc("GET /api/records/{id}", r.handleRecords)
	r.mux.HandleFunc("GET /api/events", r.handleEvents)
	r.mux.HandleFunc("GET /api/plan", r.handlePlan)
	r.mux.HandleFunc("GET /api/sip/cycles", r.handleCycles)
	r.mux.HandleFunc("POST /api/alarms/resolve", r.handleResolveAlarms)
	r.mux.HandleFunc("POST /api/batch/advance", r.handleAdvance)
	r.mux.HandleFunc("POST /api/batch/pause", r.handlePause)
	r.mux.HandleFunc("POST /api/batch/resume", r.handleResume)
	r.mux.HandleFunc("POST /api/batch/complete-phase", r.handleCompletePhase)
	r.mux.HandleFunc("POST /api/batch/local", r.handleLocal)
	r.mux.HandleFunc("POST /api/batch/unload", r.handleUnload)
	r.mux.HandleFunc("POST /api/sip/sterilize", r.handleSterilize)
	r.mux.HandleFunc("POST /api/sip/reset", r.handleReset)
	r.mux.HandleFunc("POST /api/records/archive", r.handleArchive)
	r.mux.HandleFunc("POST /api/records/trim", r.handleTrim)
	r.mux.HandleFunc("POST /api/sim/temp", r.handleSimTemp)
	r.mux.HandleFunc("GET /ws/console", r.handleWS)
	return r
}

func (r *router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

func (r *router) handleIndex(w http.ResponseWriter, req *http.Request) {
	http.ServeFile(w, req, "web/console.html")
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func (r *router) handleStatus(w http.ResponseWriter, req *http.Request) {
	units := []string{"tank-a", "tank-b", "tank-c"}
	batches := make([]any, 0, len(units))
	unloadBlocked := make(map[string]bool, len(units))
	for _, unit := range units {
		id := "B-" + unit
		if status := r.flow.Status(id); status != nil {
			batches = append(batches, status)
		}
		unloadBlocked[id] = r.gate.Blocked(id)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"batches":        batches,
		"sip":            r.sip.Units(units),
		"cip":            r.cip.AllStatus(units),
		"valves":         r.valves.Snapshot(),
		"alarms":         r.alarms.Active(),
		"unload_blocked": unloadBlocked,
		"uptime":         time.Now().Unix(),
	})
}

func (r *router) handleValves(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"valves":  r.valves.Snapshot(),
		"actions": r.journal.Items(),
		"diag":    valve.Diagnose(r.valves),
	})
}

func (r *router) handleBlockValve(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID      string `json:"id"`
		Blocked bool   `json:"blocked"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if _, ok := r.valves.Get(payload.ID); !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown valve"})
		return
	}
	if err := r.valves.MarkBlocked(payload.ID, payload.Blocked); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleInterlocks(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"interlocks": r.interlock.Segments(),
	})
}

func (r *router) handleAlarms(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"alarms":  r.alarms.Active(),
		"fatal":   r.alarms.Count(alarm.SeverityFatal),
		"summary": r.alarms.Summary(),
	})
}

func (r *router) handleTemp(w http.ResponseWriter, req *http.Request) {
	units := []string{"tank-a", "tank-b", "tank-c"}
	out := make([]map[string]any, 0, len(units))
	for _, unit := range units {
		id := "temp-" + unit
		avg, hasAvg := r.temp.Average(id, 10)
		delta, hasDelta := r.temp.Delta(id)
		maxDev, hasDev := r.temp.MaxDeviation(id, 121)
		out = append(out, map[string]any{
			"sensor":        id,
			"readings":      r.temp.History(id),
			"trend":         r.temp.Trend(id, 0.2).String(),
			"average":       avg,
			"has_average":   hasAvg,
			"delta":         delta,
			"has_delta":     hasDelta,
			"max_deviation": maxDev,
			"has_deviation": hasDev,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"sensors": out})
}

func (r *router) handleRecordList(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   r.records.Count(),
		"batches": r.records.List(),
	})
}

func (r *router) handleRecords(w http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	chain := r.records.Chain(id)
	writeJSON(w, http.StatusOK, map[string]any{
		"chain":       chain,
		"chain_ok":    record.VerifyChain(chain),
		"fingerprint": record.BatchFingerprint(chain),
		"state":       r.recordsLatest(id),
	})
}

func (r *router) recordsLatest(id string) string {
	state, _ := r.records.LatestState(id)
	return state
}

func (r *router) handleEvents(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"events":      r.bus.Replay(),
		"metrics":     r.bus.Metrics(),
		"step_done":   r.bus.CountByType(event.TypeStepCompleted),
		"step_failed": r.bus.CountByType(event.TypeStepFailed),
	})
}

func (r *router) handlePlan(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id is required"})
		return
	}
	plan := r.flow.Plan(id)
	if plan == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "batch not found"})
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (r *router) handleCycles(w http.ResponseWriter, req *http.Request) {
	unit := req.URL.Query().Get("unit")
	writeJSON(w, http.StatusOK, map[string]any{
		"cycles": r.sip.Cycles(unit),
	})
}

func (r *router) handleAdvance(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), r.cfg.StepTimeout+2*time.Second)
	defer cancel()
	if err := r.flow.Advance(ctx, payload.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handlePause(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := r.flow.Pause(payload.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleResume(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := r.flow.Resume(payload.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleCompletePhase(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID      string            `json:"id"`
		Updates map[string]string `json:"updates"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	validate := func(next map[string]string) error {
		for _, state := range next {
			if state != cip.StepCompleted && state != cip.StepPending && state != cip.StepRunning && state != cip.StepFailed {
				return errInvalidState
			}
		}
		return nil
	}
	if err := r.flow.CompletePhase(payload.ID, payload.Updates, validate); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleLocal(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID     string `json:"id"`
		Active bool   `json:"active"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := r.flow.SetLocal(payload.ID, payload.Active); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleUnload(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := r.gate.Unload(payload.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleSterilize(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID     string  `json:"id"`
		Target float64 `json:"target"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	target := payload.Target
	if target == 0 {
		target = 121
	}
	ctx, cancel := context.WithTimeout(req.Context(), r.cfg.HoldTimeout+2*time.Second)
	defer cancel()
	if err := r.sip.SterilizeAudited(ctx, payload.ID, target, r.cfg.HoldTimeout); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleReset(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Unit string `json:"unit"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	r.sip.Reset(payload.Unit)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (r *router) handleArchive(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": r.records.Archive(payload.ID),
	})
}

func (r *router) handleTrim(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		ID   string `json:"id"`
		Keep int    `json:"keep"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	removed := r.records.Trim(payload.ID, payload.Keep)
	writeJSON(w, http.StatusOK, map[string]any{
		"removed":   removed,
		"remaining": r.records.Retention(payload.ID),
	})
}

func (r *router) handleResolveAlarms(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Unit string `json:"unit"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"resolved": r.alarms.ResolveAll(payload.Unit),
	})
}

func (r *router) handleSimTemp(w http.ResponseWriter, req *http.Request) {
	var payload struct {
		Sensor string  `json:"sensor"`
		Value  float64 `json:"value"`
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	r.temp.SetReading(payload.Sensor, payload.Value)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

var errInvalidState = errState("invalid step state")

type errState string

func (e errState) Error() string { return string(e) }
