package httpapi

import (
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/jackc/pgx/v5"
)

func (a API) RegisterAudit(mux *http.ServeMux, roster [16]persona.Sheet, workerEnabled bool) {
	mux.HandleFunc("GET /api/admin/llm-calls", a.Guard(true, a.calls))
	mux.HandleFunc("GET /api/admin/world-status", a.Guard(true, func(w http.ResponseWriter, r *http.Request, u auth.Account) {
		a.status(w, r, u, roster, workerEnabled)
	}))
}

func (a API) calls(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	q := r.URL.Query()
	rows, err := a.Accounts.Pool.Query(r.Context(), `SELECT jsonb_build_object(
'id',call_id,'time',started_at,'purpose',purpose,'reason',trigger_reason,'user',involved_user_id::text,'name',display_name,'handle',handle,
'persona',persona_id,'ref',ref_id,'attempt',attempt_no,'model',model,'status',status,'reserved',reserved_micros,
'cost',settled_micros,'input',input_tokens,'output',output_tokens,'thinking',thinking_tokens,'latency',latency_ms,
'error',error_code,'letters',(SELECT count(*) FROM reply_job_inputs WHERE job_id=ref_id AND thread_id=ai_budget_ledger.thread_id),'photos',CASE WHEN jsonb_typeof(trigger_meta->'photo_count')='number' THEN trigger_meta->'photo_count' END,'catchup',trigger_meta->'catchup'='true'::jsonb)
FROM ai_budget_ledger LEFT JOIN user_profiles ON involved_user_id=user_id
WHERE ($1='' OR involved_user_id::text=$1) AND ($2='' OR persona_id=$2)
AND ($3='' OR trigger_reason=$3) AND ($4='' OR status=$4)
AND started_at>=least(date_trunc('month',now(),'UTC'),now()-interval '7 days')
ORDER BY started_at DESC,call_id`, q.Get("user"), q.Get("persona"), q.Get("reason"), q.Get("status"))
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	result, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	respond(w, result)
}

func (a API) status(w http.ResponseWriter, r *http.Request, _ auth.Account, roster [16]persona.Sheet, workerEnabled bool) {
	var response map[string]any
	err := a.Accounts.Pool.QueryRow(r.Context(), `SELECT jsonb_build_object(
'limit',monthly_limit_micros,'paused',ai_calls_paused,'models',allowed_models,'scheduler',world_scheduler_state,
'lastActive',last_user_active_at,'time',now(),
'people',ARRAY(SELECT jsonb_build_object('id',persona_id,'date',local_date,'status',status,'headline',current_status,'goal',active_goal_note,
'next',next_tick_at,'retry',next_attempt_at,'lease',lease_until,'error',last_error_code,'catchup',pending_catchup,
'anchors',CASE WHEN jsonb_typeof(daily_anchors)='object' THEN jsonb_build_object('meal',coalesce(daily_anchors->>'meal_note',''),'commute',coalesce(daily_anchors->>'commute_note',''),'detail',coalesce(daily_anchors->>'small_detail','')) ELSE jsonb_build_object('meal','','commute','','detail','') END,
'pending',(SELECT count(*) FROM persona_schedules s WHERE s.persona_id=p.persona_id AND status='scheduled'),
'completed',(SELECT count(*) FROM persona_schedules s WHERE s.persona_id=p.persona_id AND status='completed'),
'episodes',ARRAY(SELECT jsonb_build_object('date',occurred_on,'text',summary,'kind',density_kind) FROM persona_episodes e WHERE e.persona_id=p.persona_id ORDER BY seq DESC LIMIT 6),
'events',ARRAY(SELECT jsonb_build_object('date',to_char(occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD'),'workId',work_id,'kind',kind) FROM persona_events ev WHERE ev.persona_id=p.persona_id ORDER BY occurred_at DESC,event_id DESC LIMIT 6))
FROM persona_world_state p ORDER BY next_tick_at),
'users',ARRAY(SELECT jsonb_build_object('id',u.id::text,'name',display_name,'handle',handle) FROM users u LEFT JOIN user_profiles ON u.id=user_id ORDER BY u.id),
'queue',ARRAY(SELECT jsonb_build_object('id',j.id::text,'persona',t.persona_id,'user',t.user_id::text,'status',j.status,'error',j.last_error_code,
'next',j.next_attempt_at,'attempt',j.attempt_count,'due',j.deliver_at) FROM reply_jobs j JOIN threads t ON j.thread_id=t.id WHERE j.status NOT IN ('delivered','abandoned') ORDER BY j.id))
FROM app_settings`).Scan(&response)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	byID := make(map[string]persona.Sheet, len(roster))
	languages := make(map[string]string, len(roster))
	for _, s := range roster {
		if s.PersonaID == "" {
			continue
		}
		byID[s.PersonaID] = s
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	if people, ok := response["people"].([]any); ok {
		for _, item := range people {
			row, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := row["id"].(string)
			s, found := byID[id]
			if !found {
				continue
			}
			row["name"] = s.Profile.DisplayName.Text
			row["city"] = s.Profile.CurrentCity.Text
			row["country"] = s.Profile.Country.Text
			row["language"] = s.Profile.PrimaryLanguage
			row["job"] = s.Base.EducationAndWork.Text
			row["zone"] = s.Profile.TimeZone
		}
	}
	response["languages"] = languages
	response["workerEnabled"] = workerEnabled
	respond(w, response)
}
