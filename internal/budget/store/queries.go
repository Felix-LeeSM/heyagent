package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/jackc/pgx/v5"
)

type CallFilter struct {
	User    string
	Persona string
	Reason  string
	Status  string
}

type AdminCall struct {
	ID           string    `json:"id"`
	Time         time.Time `json:"time"`
	Purpose      string    `json:"purpose"`
	Reason       string    `json:"reason"`
	User         *string   `json:"user"`
	Persona      *string   `json:"persona"`
	ThreadID     *int64    `json:"-"`
	Ref          int64     `json:"ref"`
	Attempt      int       `json:"attempt"`
	Model        string    `json:"model"`
	Tier         string    `json:"tier"`
	Status       string    `json:"status"`
	Reserved     int64     `json:"reserved"`
	Cost         *int64    `json:"cost"`
	Input        *int64    `json:"input"`
	Cached       *int64    `json:"cached"`
	Output       *int64    `json:"output"`
	Thinking     *int64    `json:"thinking"`
	Latency      *int64    `json:"latency"`
	Error        *string   `json:"error"`
	Photos       *int      `json:"photos"`
	Catchup      bool      `json:"catchup"`
	ToolRound    int       `json:"toolRound"`
	ToolCalls    []string  `json:"toolCalls"`
	Diagnostic   *string   `json:"diagnostic"`
	FinishReason *string   `json:"finishReason"`
	SavedMicros  *int64    `json:"savedMicros"`
}

const MonthlySearchLimit = 3000

const searchTotals = `SELECT coalesce(sum(search_queries),0), count(*) FILTER (WHERE search_queries IS NULL)
FROM ai_budget_ledger WHERE trigger_reason='work_search' AND started_at>=date_trunc('month',now(),'UTC')`

type AdminSettings struct {
	SearchQueries, SearchPending int
	Limit                        int64              `json:"limit"`
	Paused                       bool               `json:"paused"`
	Models                       []string           `json:"models"`
	ModelRoutes                  budget.ModelRoutes `json:"modelRoutes"`
	Scheduler                    string             `json:"scheduler"`
	LastActive                   *time.Time         `json:"lastActive"`
	Time                         time.Time          `json:"time"`
}

func (l Ledger) GetSettings(ctx context.Context) (AdminSettings, error) {
	var s AdminSettings
	var rawRoutes []byte
	err := l.Pool.QueryRow(ctx, `SELECT monthly_limit_micros,ai_calls_paused,allowed_models,model_routes,world_scheduler_state,last_user_active_at,now()
FROM app_settings WHERE singleton`).Scan(&s.Limit, &s.Paused, &s.Models, &rawRoutes, &s.Scheduler, &s.LastActive, &s.Time)
	if err == nil && len(rawRoutes) > 0 {
		if e := json.Unmarshal(rawRoutes, &s.ModelRoutes); e != nil {
			return s, e
		}
	}
	if err == nil {
		err = l.Pool.QueryRow(ctx, searchTotals).Scan(&s.SearchQueries, &s.SearchPending)
	}
	return s, err
}

func (l Ledger) ListCalls(ctx context.Context, f CallFilter) ([]AdminCall, error) {
	rows, err := l.Pool.Query(ctx, `SELECT call_id::text,started_at,purpose,trigger_reason,involved_user_id::text,persona_id,thread_id,ref_id,
attempt_no,model,tier,status,reserved_micros,settled_micros,input_tokens,cached_tokens,output_tokens,thinking_tokens,latency_ms,error_code,
CASE WHEN jsonb_typeof(trigger_meta->'photo_count')='number' THEN (trigger_meta->>'photo_count')::int END,
coalesce(trigger_meta->'catchup'='true'::jsonb,false),
coalesce(CASE WHEN jsonb_typeof(trigger_meta->'tool_round')='number' THEN (trigger_meta->>'tool_round')::int END,0),
ARRAY(SELECT jsonb_array_elements_text(CASE WHEN jsonb_typeof(trigger_meta->'tool_calls')='array' THEN trigger_meta->'tool_calls' ELSE '[]'::jsonb END)),
nullif(trigger_meta->>'diagnostic',''),nullif(trigger_meta->>'finish_reason',''),
CASE WHEN jsonb_typeof(trigger_meta->'saved_micros')='number' THEN (trigger_meta->>'saved_micros')::bigint END
FROM ai_budget_ledger
WHERE ($1='' OR involved_user_id::text=$1) AND ($2='' OR persona_id=$2)
AND ($3='' OR trigger_reason=$3) AND ($4='' OR status=$4)
AND started_at>=least(date_trunc('month',now(),'UTC'),now()-interval '7 days')
ORDER BY started_at DESC,call_id`, f.User, f.Persona, f.Reason, f.Status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminCall])
}
