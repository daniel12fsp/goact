package app

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"toolkit/core"
)

const defaultCalendarSyncLogPath = "/tmp/calendar_sync.log"

var calendarSyncURLPattern = regexp.MustCompile(`https?://\S+`)

func (b *App) startCalendarSyncWorker(parent context.Context) {
	if b.calendarSvc == nil {
		return
	}
	b.calendarSyncMu.Lock()
	defer b.calendarSyncMu.Unlock()
	if b.calendarSyncDone != nil {
		return
	}

	ctx, cancel := context.WithCancel(parent)
	forceCh := make(chan struct{}, 1)
	done := make(chan struct{})
	b.calendarSyncCancel = cancel
	b.calendarSyncDone = done
	b.calendarForceSyncCh = forceCh
	go b.runCalendarSyncWorker(ctx, forceCh, done)
}

func (b *App) stopCalendarSyncWorker() {
	b.calendarSyncMu.Lock()
	cancel := b.calendarSyncCancel
	done := b.calendarSyncDone
	b.calendarSyncCancel = nil
	b.calendarSyncDone = nil
	b.calendarForceSyncCh = nil
	b.calendarSyncMu.Unlock()

	if cancel == nil || done == nil {
		return
	}
	cancel()
	<-done
}

func (b *App) runCalendarSyncWorker(ctx context.Context, forceCh <-chan struct{}, done chan<- struct{}) {
	defer close(done)

	logFile, err := os.OpenFile(b.calendarSyncLogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		core.EmitError("calendar sync log open", err)
	}
	defer func() {
		if logFile != nil {
			if cerr := logFile.Close(); cerr != nil {
				core.EmitError("calendar sync log close", cerr)
			}
		}
	}()

	b.writeCalendarSyncLog(logFile, "worker_start", fmt.Sprintf("status=ok interval=%s", calendarSyncInterval))
	run := func(trigger string) {
		b.runLoggedCalendarSync(logFile, trigger)
	}
	run("initial")

	ticker := time.NewTicker(calendarSyncInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			b.writeCalendarSyncLog(logFile, "worker_stop", "status=ok reason=context_cancel")
			return
		case <-ticker.C:
			run("interval")
		case <-forceCh:
			run("force")
		}
	}
}

func (b *App) runLoggedCalendarSync(logFile *os.File, trigger string) {
	started := time.Now()
	b.writeCalendarSyncLog(logFile, "sync_start", fmt.Sprintf("trigger=%s", trigger))
	err := b.syncCalendars()
	durationMs := time.Since(started).Milliseconds()
	status := "ok"
	fields := fmt.Sprintf("trigger=%s status=%s duration_ms=%d", trigger, status, durationMs)
	if b.calendarSvc != nil {
		fields += fmt.Sprintf(" calendar_status=%v occurrences=%d", b.calendarSvc.Status(), len(b.calendarSvc.Occurrences()))
	}
	if err != nil {
		status = "error"
		fields = fmt.Sprintf("trigger=%s status=%s duration_ms=%d error=%q", trigger, status, durationMs, sanitizeCalendarSyncLogValue(err.Error()))
		if b.calendarSvc != nil {
			fields += fmt.Sprintf(" calendar_status=%v occurrences=%d", b.calendarSvc.Status(), len(b.calendarSvc.Occurrences()))
		}
	}
	b.writeCalendarSyncLog(logFile, "sync_complete", fields)
}

func (b *App) writeCalendarSyncLog(logFile *os.File, operation, fields string) {
	if logFile == nil {
		return
	}
	line := fmt.Sprintf("%s source=calendar_sync operation=%s %s\n", time.Now().UTC().Format(time.RFC3339Nano), operation, fields)
	if _, err := logFile.WriteString(line); err != nil {
		core.EmitError("calendar sync log write", err)
	}
}

func sanitizeCalendarSyncLogValue(value string) string {
	value = calendarSyncURLPattern.ReplaceAllString(value, "<redacted-url>")
	return strings.ReplaceAll(value, "\n", " ")
}
