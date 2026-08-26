package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

func main() {
	addr := flag.String("addr", "0.0.0.0:8090", "listen address")
	dataDir := flag.String("dir", "data", "batch record directory")
	flag.Parse()

	cfg := config.Load()
	if *addr != "" {
		cfg.ListenAddr = *addr
	}
	if *dataDir != "" {
		cfg.DataDir = *dataDir
	}
	cfg.WithDefaults()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	bus := event.NewBus()
	valves := valve.NewManager()
	interlock := valve.NewInterlock()
	journal := valve.NewJournal()
	tempMonitor := temp.NewMonitor(cfg.PollInterval, cfg.StableWindow)
	records := record.New(cfg.DataDir)
	alarmManager := alarm.NewManager()
	dispatcher := alarm.NewDispatcher(alarmManager, bus)
	cipUnit := cip.New("cip-1", valves, interlock, tempMonitor, records, dispatcher, bus, journal)
	registry := batch.NewRegistry()
	flow := batch.NewFlow(registry, cipUnit, records, dispatcher, bus, cfg)
	sipService := sip.NewAudited(cipUnit, flow)
	gate := sip.NewGate(flow)

	registerEquipment(valves, interlock, tempMonitor, cipUnit, registry)
	_ = flow.Recover()

	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           newRouter(cfg, bus, valves, interlock, tempMonitor, records, alarmManager, cipUnit, flow, sipService, gate, journal),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ticker := time.NewTicker(cfg.PollInterval)
	defer ticker.Stop()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	failedEvents := bus.Subscribe(event.TypeStepFailed, 8)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				tempMonitor.Tick()
			case failed := <-failedEvents:
				log.Printf("step failed: unit=%s step=%s msg=%s", failed.Unit, failed.Step, failed.Message)
			}
		}
	}()

	go func() {
		log.Printf("pharmacipsip listening on %s", cfg.ListenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	flow.CaptureCheckpoint()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
}
