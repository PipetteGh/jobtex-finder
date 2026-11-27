package agents

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

// SaveCheckpoint persists durable progress for a task, intent, worker, or application into PostgreSQL
// so any restart, network drop, or LLM provider disconnect can resume cleanly from the exact last step.
func (e *Engine) SaveCheckpoint(ctx context.Context, taskID, scopeType, scopeID, stage, status, lastErr string, retryAfter *time.Time, state map[string]any) {
	if e == nil || e.store == nil || taskID == "" || scopeID == "" {
		return
	}
	if status == "" {
		status = "active"
	}
	if state == nil {
		state = map[string]any{}
	}
	_, _ = e.store.Pool.Exec(ctx, `
		INSERT INTO execution_checkpoints (task_id, scope_type, scope_id, stage, status, last_error, retry_after, attempt_count, state_json, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8, NOW())
		ON CONFLICT (task_id, scope_type, scope_id) DO UPDATE SET
			stage = EXCLUDED.stage,
			status = EXCLUDED.status,
			last_error = EXCLUDED.last_error,
			retry_after = EXCLUDED.retry_after,
			attempt_count = execution_checkpoints.attempt_count + 1,
			state_json = execution_checkpoints.state_json || EXCLUDED.state_json,
			updated_at = NOW()
	`, taskID, scopeType, scopeID, stage, status, lastErr, retryAfter, state)

	// Also mirror the latest task-level checkpoint into tasks.checkpoint_state for instant UI inspection.
	summary := map[string]any{
		"last_scope":  scopeType,
		"last_id":     scopeID,
		"last_stage":  stage,
		"status":      status,
		"last_error":  lastErr,
		"updated_at":  time.Now().UTC().Format(time.RFC3339),
	}
	if retryAfter != nil {
		summary["retry_after"] = retryAfter.UTC().Format(time.RFC3339)
	}
	_, _ = e.store.Pool.Exec(ctx, `
		UPDATE tasks SET checkpoint_state = COALESCE(checkpoint_state, '{}'::jsonb) || $2::jsonb, updated_at = NOW()
		WHERE id = $1
	`, taskID, summary)
}

// IsTransientOutageError classifies temporary network drops, LLM model disconnects, rate limits,
// or browser-service restarts that should checkpoint & auto-resume instead of permanently failing.
func IsTransientOutageError(err error) bool {
	if err == nil {
		return false
	}
	low := strings.ToLower(err.Error())
	markers := []string{
		"connection refused", "connection reset", "no such host", "i/o timeout",
		"context deadline exceeded", "client.timeout", "unexpected eof", "eof",
		"broken pipe", "network is unreachable", "temporary failure",
		"browser service unreachable", "ollama", "502", "503", "504", "429",
		"rate limit", "model not loaded", "server closed", "tls handshake timeout",
	}
	for _, m := range markers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return false
}

// runResilienceWatchdog monitors paused transient checkpoints & stalled running tasks every 30s.
// As soon as network/LLM/browser connectivity returns, it automatically restores interrupted intents
// from their exact saved checkpoint and resumes autonomous execution until the goal is achieved.
func (e *Engine) runResilienceWatchdog() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-e.baseCtx.Done():
			return
		case <-ticker.C:
			e.resumeTransientCheckpoints(e.baseCtx)
		}
	}
}

func (e *Engine) resumeTransientCheckpoints(ctx context.Context) {
	if e == nil || e.store == nil {
		return
	}
	// Verify browser microservice health before waking browser-bound checkpoints
	browserOK := true
	if e.browser != nil {
		hCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		if _, err := e.browser.Health(hCtx); err != nil {
			browserOK = false
		}
		cancel()
	}

	// 1. Reclaim any intents that died due to transient network/LLM/browser outages on still-active tasks
	rows, err := e.store.Pool.Query(ctx, `
		SELECT DISTINCT ti.task_id::text
		FROM task_intents ti
		JOIN tasks t ON t.id = ti.task_id
		WHERE t.status = 'running'
		  AND ti.status IN ('dead_letter','failed')
		  AND ti.updated_at < NOW() - INTERVAL '30 seconds'
		  AND (
			LOWER(COALESCE(ti.error_message,'')) ~ '(connection refused|connection reset|no such host|timeout|eof|unreachable|502|503|504|429|ollama|rate limit|broken pipe)'
		  )
	`)
	if err != nil {
		return
	}
	var recoverTasks []string
	for rows.Next() {
		var tid string
		if rows.Scan(&tid) == nil && tid != "" {
			recoverTasks = append(recoverTasks, tid)
		}
	}
	rows.Close()

	// 2. Also inspect explicit paused_transient checkpoints whose retry_after window has arrived
	cpRows, err := e.store.Pool.Query(ctx, `
		SELECT DISTINCT ec.task_id::text
		FROM execution_checkpoints ec
		JOIN tasks t ON t.id = ec.task_id
		WHERE t.status = 'running'
		  AND ec.status = 'paused_transient'
		  AND (ec.retry_after IS NULL OR ec.retry_after <= NOW())
	`)
	if err == nil {
		seen := map[string]bool{}
		for _, id := range recoverTasks {
			seen[id] = true
		}
		for cpRows.Next() {
			var tid string
			if cpRows.Scan(&tid) == nil && tid != "" && !seen[tid] {
				recoverTasks = append(recoverTasks, tid)
				seen[tid] = true
			}
		}
		cpRows.Close()
	}

	if len(recoverTasks) == 0 || !browserOK {
		return
	}

	for _, tid := range recoverTasks {
		tag, _ := e.store.Pool.Exec(ctx, `
			UPDATE task_intents
			SET status='pending', retry_count=0, claimed_by='', claimed_at=NULL, heartbeat_at=NULL,
			    error_message='', updated_at=NOW()
			WHERE task_id=$1 AND status IN ('dead_letter','failed')
			  AND LOWER(COALESCE(error_message,'')) ~ '(connection refused|connection reset|no such host|timeout|eof|unreachable|502|503|504|429|ollama|rate limit|broken pipe)'
		`, tid)
		_, _ = e.store.Pool.Exec(ctx, `
			UPDATE execution_checkpoints
			SET status='resumed', retry_after=NULL, updated_at=NOW()
			WHERE task_id=$1 AND status='paused_transient'
		`, tid)
		if tag.RowsAffected() > 0 {
			log.Printf("[checkpoint-watchdog] Auto-resumed %d transiently interrupted intent(s) on task %s from saved checkpoints", tag.RowsAffected(), tid)
			e.SaveCheckpoint(ctx, tid, "task", tid, "auto_resumed_after_outage", "resumed", "", nil, map[string]any{
				"restored_intents": tag.RowsAffected(),
			})
			e.hub.Publish(ctx, ActivityEvent{
				TaskID: tid, AgentRole: "main_brain", EventType: "checkpoint_resumed", Severity: "info",
				Message: fmt.Sprintf("Resilience Watchdog automatically restored %d interrupted step(s) from saved checkpoint after connectivity recovered.", tag.RowsAffected()),
			})
			_ = e.StartTask(ctx, tid)
		}
	}
}
