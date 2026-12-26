package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/jackc/pgx/v5"
)

type Mail struct {
	API
	Roster [16]persona.Sheet
	Bucket *objectstore.Bucket
	Clock  func() time.Time
}

func (m Mail) Register(mux *http.ServeMux) {
	for path, handler := range map[string]func(http.ResponseWriter, *http.Request, auth.Account){
		"GET /api/people": m.people, "GET /api/people/{id}": m.people,
		"PUT /api/people/{id}/favourite": m.favourite, "DELETE /api/people/{id}/favourite": m.favourite,
		"PUT /api/threads/{id}/read/{letter}": m.read, "GET /api/inbox": m.inbox, "GET /api/threads/{id}": m.thread, "POST /api/threads/{id}": m.send,
	} {
		mux.HandleFunc(path, m.Guard(false, func(w http.ResponseWriter, r *http.Request, a auth.Account) {
			var ids public.Population
			for i, s := range m.Roster {
				ids[i] = s.PersonaID
			}
			if ids.Sync(r.Context(), m.Accounts.Pool, m.Clock(), true) != nil {
				unavailable(w)
				return
			}
			handler(w, r, a)
		}))
	}
}

func unavailable(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) }
func (m Mail) find(id string) (persona.Sheet, bool) {
	for _, s := range m.Roster {
		if id != "" && s.PersonaID == id {
			return s, true
		}
	}
	return persona.Sheet{}, false
}

func (m Mail) people(w http.ResponseWriter, r *http.Request, a auth.Account) {
	q := r.URL.Query()
	out := []map[string]any{}
	for _, s := range m.Roster {
		p := s.Profile
		if s.PersonaID == "" || r.PathValue("id") != "" && s.PersonaID != r.PathValue("id") || q.Get("language") != "" && p.PrimaryLanguage != q.Get("language") || q.Get("trait") != "" && !slices.Contains(p.Traits, q.Get("trait")) {
			continue
		}
		var status string
		var fav bool
		if err := m.Accounts.Pool.QueryRow(r.Context(), `SELECT current_status,EXISTS(SELECT FROM user_favourites WHERE user_id=$1 AND persona_id=$2) FROM persona_world_state WHERE persona_id=$2`, a.ID, s.PersonaID).Scan(&status, &fav); err != nil {
			unavailable(w)
			return
		}
		interests := make([]string, 0, len(p.Interests))
		for _, item := range p.Interests {
			if item.Text != "" {
				interests = append(interests, item.Text)
			}
		}
		row := map[string]any{
			"id":           s.PersonaID,
			"name":         p.DisplayName.Text,
			"handle":       p.Handle,
			"age":          p.DisplayAge,
			"gender":       p.Gender,
			"hometown":     p.Hometown.Text,
			"city":         p.CurrentCity.Text,
			"country":      p.Country.Text,
			"hometownNote": p.HometownNote.Text,
			"quote":        p.ShortQuote.Text,
			"language":     p.PrimaryLanguage,
			"status":       status,
			"favourite":    fav,
			"traits":       p.Traits,
			"interests":    interests,
			"about":        p.AboutMe.Text,
			"avatar":       p.AvatarPhotoID,
			"zone":         p.TimeZone,
			"distance":     p.DistanceKm,
			"pace":         p.ReplyPaceLabel.Text,
		}
		if r.PathValue("id") != "" {
			respond(w, row)
			return
		}
		out = append(out, row)
	}
	if r.PathValue("id") != "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	respond(w, out)
}

func (m Mail) favourite(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	sql := "DELETE FROM user_favourites WHERE user_id=$1 AND persona_id=$2"
	if r.Method == http.MethodPut {
		sql = "INSERT INTO user_favourites(user_id,persona_id) VALUES($1,$2) ON CONFLICT DO NOTHING"
	}
	if _, err := m.Accounts.Pool.Exec(r.Context(), sql, a.ID, s.PersonaID); err != nil {
		unavailable(w)
		return
	}
	respond(w, true)
}

func (m Mail) send(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 9<<20)
	reader, err := r.MultipartReader()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var files [][]byte
	var text string
	seen := false
	for {
		part, e := reader.NextPart()
		if errors.Is(e, io.EOF) {
			break
		}
		if e != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch part.FormName() {
		case "text":
			raw, e := io.ReadAll(io.LimitReader(part, 8001))
			if e != nil || seen || len(raw) > 8000 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			text = string(raw)
			seen = true
		case "photos":
			if len(files) >= 2 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			raw, e := io.ReadAll(io.LimitReader(part, (4<<20)+1))
			if e != nil || len(raw) > 4<<20 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			files = append(files, raw)
		default:
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	if !(letters.Input{Text: text, Photos: len(files)}).Valid() {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	pool := m.Accounts.Pool
	var uploads []objectstore.Upload
	for _, file := range files {
		if m.Bucket == nil {
			unavailable(w)
			return
		}
		img, err := photos.Normalize(file)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		u, err := m.Bucket.Upload(ctx, pool, img)
		if err != nil {
			unavailable(w)
			return
		}
		uploads = append(uploads, u)
	}
	if err := m.save(ctx, s, a.ID, text, uploads); err != nil {
		unavailable(w)
		return
	}
	respond(w, true)
}

func (m Mail) save(ctx context.Context, s persona.Sheet, user int64, text string, uploads []objectstore.Upload) error {
	return pgx.BeginFunc(ctx, m.Accounts.Pool, func(tx pgx.Tx) error {
		var thread, id int64
		if err := tx.QueryRow(ctx, `INSERT INTO threads(user_id,persona_id) VALUES($1,$2)
ON CONFLICT(user_id,persona_id) DO UPDATE SET last_activity_at=now() RETURNING id`, user, s.PersonaID).Scan(&thread); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO relationship_state(thread_id,first_letter_at) VALUES($1,now()) ON CONFLICT DO NOTHING", thread); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at)
SELECT $1,coalesce(max(seq),0)+1,'user',$2,$3,now(),now() FROM letters WHERE thread_id=$1 RETURNING id`, thread, letters.Split(text), text).Scan(&id); err != nil {
			return err
		}
		for _, u := range uploads {
			if err := u.Attach(ctx, tx, id); err != nil {
				return err
			}
		}
		at := m.Clock()
		_, err := tx.Exec(ctx, `WITH candidate AS (
SELECT id FROM reply_jobs WHERE thread_id=$1 AND status='queued' AND scheduled_write_at>$3 FOR UPDATE
), eligible AS (
SELECT c.id FROM candidate c JOIN reply_job_inputs i ON i.job_id=c.id JOIN letters l ON l.id=i.letter_id
WHERE NOT EXISTS(SELECT FROM letters pending WHERE pending.thread_id=$1 AND pending.sender='user' AND pending.id!=$2 AND NOT EXISTS(SELECT FROM reply_job_inputs used WHERE used.letter_id=pending.id))
GROUP BY c.id HAVING count(l.read_at)=0 AND sum(char_length(l.original_text))+$4<=6000
AND sum((SELECT count(*) FROM letter_photos f WHERE f.letter_id=l.id))+$5<=4)
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) SELECT id,$1,$2 FROM eligible`, thread, id, at, len([]rune(text)), len(uploads))
		if err != nil {
			return err
		}
		return mail.Queue(ctx, tx, thread, s, at)
	})
}

const progress = `CASE WHEN j.status='scheduled' THEN 'scheduled' WHEN j.status IN ('failed_hold','budget_hold') OR j.attempt_count>0 THEN 'delayed'
WHEN j.status IS NOT NULL THEN 'sending' ELSE 'delivered' END`
const pendingJob = ` LEFT JOIN reply_jobs j ON j.thread_id=t.id AND j.status NOT IN ('delivered','abandoned') `

func (m Mail) inbox(w http.ResponseWriter, r *http.Request, a auth.Account) {
	rows, err := m.Accounts.Pool.Query(r.Context(), `SELECT t.persona_id,t.unread_count,`+progress+`,t.last_activity_at,
CASE WHEN j.status='scheduled' THEN j.deliver_at END,
coalesce((SELECT left(original_text,120) FROM letters WHERE thread_id=t.id AND delivered_at IS NOT NULL ORDER BY seq DESC LIMIT 1),''),
EXISTS(SELECT FROM letter_photos f WHERE f.letter_id=(SELECT id FROM letters WHERE thread_id=t.id AND delivered_at IS NOT NULL ORDER BY seq DESC LIMIT 1))
FROM threads t`+pendingJob+`WHERE t.user_id=$1 ORDER BY (t.unread_count>0) DESC,t.last_activity_at DESC,t.id`, a.ID)
	if err != nil {
		unavailable(w)
		return
	}
	out := []map[string]any{}
	var id, state, preview string
	var unread int
	var lastAt time.Time
	var due *time.Time
	var hasPhoto bool
	_, err = pgx.ForEachRow(rows, []any{&id, &unread, &state, &lastAt, &due, &preview, &hasPhoto}, func() error {
		s, _ := m.find(id)
		out = append(out, map[string]any{
			"personaId": id,
			"name":      s.Profile.DisplayName.Text,
			"city":      s.Profile.CurrentCity.Text,
			"language":  s.Profile.PrimaryLanguage,
			"zone":      s.Profile.TimeZone,
			"distance":  s.Profile.DistanceKm,
			"preview":   preview,
			"unread":    unread,
			"state":     state,
			"lastAt":    lastAt,
			"due":       due,
			"hasPhoto":  hasPhoto,
		})
		return nil
	})
	if err != nil {
		unavailable(w)
		return
	}
	respond(w, out)
}

func (m Mail) thread(w http.ResponseWriter, r *http.Request, a auth.Account) {
	s, ok := m.find(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	ctx := r.Context()
	var state string
	var due *time.Time
	var list []map[string]any
	err := pgx.BeginFunc(ctx, m.Accounts.Pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `SELECT t.id,`+progress+`,CASE WHEN j.status='scheduled' THEN j.deliver_at END FROM threads t`+pendingJob+`
WHERE t.user_id=$1 AND t.persona_id=$2 FOR UPDATE OF t`, a.ID, s.PersonaID).Scan(&id, &state, &due)
		if errors.Is(err, pgx.ErrNoRows) {
			state = "empty"
			return nil
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT jsonb_build_object('id',l.id::text,'from',l.sender,'body',l.paragraphs,'sent',l.sent_at,'read',l.read_at,
'photos',ARRAY(SELECT id::text FROM letter_photos WHERE letter_id=l.id ORDER BY id),
'notes',ARRAY(SELECT jsonb_build_object('id',id::text,'kind',kind,'paragraph',paragraph_index,'sentence',sentence_index) FROM letter_notes WHERE letter_id=l.id AND visible_at<=now()))
FROM letters l WHERE l.thread_id=$1 AND l.delivered_at IS NOT NULL ORDER BY l.seq`, id)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		return err
	})
	if err != nil {
		unavailable(w)
		return
	}
	if list == nil {
		list = []map[string]any{}
	}
	respond(w, map[string]any{"state": state, "due": due, "letters": list})
}

func (m Mail) read(w http.ResponseWriter, r *http.Request, a auth.Account) {
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, m.Accounts.Pool, func(tx pgx.Tx) error {
		var thread, through int64
		if err := tx.QueryRow(ctx, `SELECT t.id,l.seq FROM threads t JOIN letters l ON l.thread_id=t.id WHERE t.user_id=$1 AND t.persona_id=$2 AND l.id::text=$3 AND l.delivered_at IS NOT NULL FOR UPDATE OF t`, a.ID, r.PathValue("id"), r.PathValue("letter")).Scan(&thread, &through); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE letters SET read_at=now() WHERE thread_id=$1 AND seq<=$2 AND sender='persona' AND delivered_at IS NOT NULL AND read_at IS NULL`, thread, through); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE threads SET unread_count=(SELECT count(*) FROM letters WHERE thread_id=$1 AND sender='persona' AND delivered_at IS NOT NULL AND read_at IS NULL) WHERE id=$1`, thread)
		return err
	})
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
