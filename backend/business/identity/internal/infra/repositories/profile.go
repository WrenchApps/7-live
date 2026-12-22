package repositories

import (
	"context"
	"database/sql"
	"github.com/lib/pq"
	"seven/identity/internal/domain"
)

const fields = `COALESCE(name,''), COALESCE(to_char(birth_date,'YYYY-MM-DD'),''),
 COALESCE(church,''), COALESCE(district,''), COALESCE(goals,'{}'), COALESCE(reminders,false)`

func readProfile(row *sql.Row) (domain.Profile, error) {
	var p domain.Profile
	err := row.Scan(&p.Name, &p.BirthDate, &p.Church, &p.District, pq.Array(&p.Goals), &p.Reminders)
	if err == sql.ErrNoRows {
		err = domain.Unauthorized
	}
	return p, err
}

func (s Store) Profile(ctx context.Context, hash []byte) (domain.Profile, error) {
	return readProfile(s.DB.QueryRowContext(ctx, `SELECT `+fields+`
 FROM sessions LEFT JOIN profiles USING(account_id)
 WHERE token_hash=$1 AND expires_at>now()`, hash))
}

// Authorize and write in one statement, preserving omitted fields even on concurrent edits.
func (s Store) SaveProfile(ctx context.Context, hash []byte, e domain.ProfileEdit) (domain.Profile, error) {
	var goals []string
	if e.Goals != nil {
		goals = *e.Goals
	}
	return readProfile(s.DB.QueryRowContext(ctx, `
 INSERT INTO profiles(account_id,name,birth_date,church,district,goals,reminders)
 SELECT account_id,$2,NULLIF($3::text,'')::date,COALESCE($4,''),COALESCE($5,''),
        COALESCE($6::text[],'{}'),COALESCE($7,false)
 FROM sessions WHERE token_hash=$1 AND expires_at>now()
 ON CONFLICT(account_id) DO UPDATE SET
 name=excluded.name,
 birth_date=CASE WHEN $3 IS NULL THEN profiles.birth_date ELSE excluded.birth_date END,
 church=COALESCE($4,profiles.church),district=COALESCE($5,profiles.district),
 goals=COALESCE($6,profiles.goals),reminders=COALESCE($7,profiles.reminders)
 RETURNING `+fields, hash, e.Name, e.BirthDate, e.Church, e.District, pq.Array(goals), e.Reminders))
}
