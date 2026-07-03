package app

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"toolkit/apps/bar/calendar"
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
	out := b.syncCalendars()
	durationMs := time.Since(started).Milliseconds()
	status := "ok"
	counts := calendar.CountRelevantChanges(out.Results)
	fields := fmt.Sprintf("trigger=%s status=%s duration_ms=%d added=%d changed=%d deleted=%d", trigger, status, durationMs, counts.Added, counts.Changed, counts.Deleted)
	if details := calendarSyncChangeDetails(out.Results); details != "" {
		fields += fmt.Sprintf(" events=%q", details)
	}
	if resp := calendarSyncSourceResponses(out.Results); resp != "" {
		fields += fmt.Sprintf(" source_responses=%s", resp)
	}
	if hdrs := calendarSyncSourceHeaders(out.Results); hdrs != "" {
		fields += fmt.Sprintf(" source_headers=%s", hdrs)
	}
	if b.calendarSvc != nil {
		fields += fmt.Sprintf(" calendar_status=%v occurrences=%d", b.calendarSvc.Status(), len(b.calendarSvc.Occurrences()))
	}
	if out.Err != nil {
		status = "error"
		fields = fmt.Sprintf("trigger=%s status=%s duration_ms=%d added=%d changed=%d deleted=%d error=%q", trigger, status, durationMs, counts.Added, counts.Changed, counts.Deleted, sanitizeCalendarSyncLogValue(out.Err.Error()))
		if details := calendarSyncChangeDetails(out.Results); details != "" {
			fields += fmt.Sprintf(" events=%q", details)
		}
		if resp := calendarSyncSourceResponses(out.Results); resp != "" {
			fields += fmt.Sprintf(" source_responses=%s", resp)
		}
		if hdrs := calendarSyncSourceHeaders(out.Results); hdrs != "" {
			fields += fmt.Sprintf(" source_headers=%s", hdrs)
		}
		if body := calendarSyncSourceBodies(out.Results); body != "" {
			fields += fmt.Sprintf(" source_body=%s", body)
		}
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
	value = calendar.RedactEmails(value)
	return strings.ReplaceAll(value, "\n", " ")
}

const maxCalendarSyncLoggedEvents = 12
const maxCalendarSyncLoggedBody = 500
const maxCalendarSyncLoggedFieldValue = 160

func calendarSyncSourceHeaders(results []calendar.SyncResult) string {
	parts := make([]string, 0, len(results))
	for _, res := range results {
		if res.Headers == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s:%s", sanitizeCalendarSyncLogValue(res.CalendarID), sanitizeCalendarSyncLogValue(res.Headers)))
	}
	return strings.Join(parts, ";")
}

func calendarSyncSourceBodies(results []calendar.SyncResult) string {
	parts := make([]string, 0, len(results))
	for _, res := range results {
		if len(res.RawBody) == 0 {
			continue
		}
		body := sanitizeCalendarSyncLogValue(string(res.RawBody))
		if len(body) > maxCalendarSyncLoggedBody {
			body = body[:maxCalendarSyncLoggedBody] + "..."
		}
		parts = append(parts, fmt.Sprintf("%s:%s", sanitizeCalendarSyncLogValue(res.CalendarID), body))
	}
	return strings.Join(parts, ";")
}

func calendarSyncSourceResponses(results []calendar.SyncResult) string {
	parts := make([]string, 0, len(results))
	for _, res := range results {
		etag := res.ETag
		if etag == "" {
			etag = "-"
		}
		parts = append(parts, fmt.Sprintf("%s:%d:%s", sanitizeCalendarSyncLogValue(res.CalendarID), res.HTTPStatus, sanitizeCalendarSyncLogValue(etag)))
	}
	return strings.Join(parts, ";")
}

func calendarSyncChangeDetails(results []calendar.SyncResult) string {
	details := make([]string, 0)
	appendEvents := func(kind string, events []calendar.Event, updateDiffs map[string][]calendar.EventFieldDiff) {
		for _, ev := range events {
			if len(details) >= maxCalendarSyncLoggedEvents {
				return
			}
			if !calendar.RelevantEvent(ev) {
				continue
			}
			title := sanitizeCalendarSyncLogValue(ev.Summary)
			if title == "" {
				title = "<untitled>"
			}
			detail := fmt.Sprintf("%s:%s:%s:%s", kind, sanitizeCalendarSyncLogValue(ev.CalendarID), calendar.EventPublicID(ev), title)
			if fields := updateDiffs[calendarSyncEventDiffKey(ev)]; len(fields) > 0 {
				detail += ":fields=" + calendarSyncFieldDiffDetails(fields)
			}
			details = append(details, detail)
		}
	}
	for _, res := range results {
		appendEvents("added", res.Added, nil)
		appendEvents("changed", res.Updated, calendarSyncUpdateDiffsByEventKey(res.UpdateDiffs))
		appendEvents("deleted", res.Removed, nil)
	}
	if len(details) == 0 {
		return ""
	}
	return strings.Join(details, ";")
}

func calendarSyncUpdateDiffsByEventKey(diffs []calendar.EventUpdateDiff) map[string][]calendar.EventFieldDiff {
	out := make(map[string][]calendar.EventFieldDiff, len(diffs))
	for _, diff := range diffs {
		out[calendarSyncEventDiffKey(diff.Event)] = diff.Fields
	}
	return out
}

func calendarSyncEventDiffKey(ev calendar.Event) string {
	key := ev.UID
	if !ev.RecurrenceID.IsZero() {
		key += "\x00" + ev.RecurrenceID.UTC().Format(time.RFC3339Nano)
	}
	return key
}

func calendarSyncFieldDiffDetails(diffs []calendar.EventFieldDiff) string {
	parts := make([]string, 0, len(diffs))
	for _, diff := range diffs {
		parts = append(parts, fmt.Sprintf("%s[%s=>%s]", sanitizeCalendarSyncLogValue(diff.Field), calendarSyncFieldValue(diff.Previous), calendarSyncFieldValue(diff.Current)))
	}
	return strings.Join(parts, ",")
}

func calendarSyncFieldValue(value string) string {
	value = sanitizeCalendarSyncLogValue(value)
	value = strings.ReplaceAll(value, ";", ",")
	value = strings.ReplaceAll(value, "\t", " ")
	if value == "" {
		return "<empty>"
	}
	if len(value) > maxCalendarSyncLoggedFieldValue {
		return value[:maxCalendarSyncLoggedFieldValue] + "..."
	}
	return value
}
