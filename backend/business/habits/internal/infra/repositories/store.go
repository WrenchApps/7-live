package repositories

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"seven/habits/internal/domain"
)

type Store struct{ DB *sql.DB }

func (s Store) Owner(ctx context.Context, token string) (int64, error) {
	hash := sha256.Sum256([]byte(token))
	var id int64
	err := s.DB.QueryRowContext(ctx, "SELECT account_id FROM sessions WHERE token_hash=$1 AND expires_at>now()", hash[:]).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, domain.Unauthorized
	}
	return id, err
}

func (s Store) Range(ctx context.Context, account int64, start, end string) (domain.Calendar, error) {
	rows, err := s.DB.QueryContext(ctx, `
 WITH dates AS (SELECT $2::date+i AS day FROM generate_series(0,$3::date-$2::date) AS i)
 SELECT to_char(d.day,'YYYY-MM-DD'),h.id,h.name,h.pillar,h.unit,t.target,COALESCE(r.total,0),
 CASE WHEN h.archived_from IS NULL THEN COALESCE(n.target,0) ELSE 0 END,
 COALESCE(h.archived_from=d.day+1,false)
 FROM dates d CROSS JOIN habits h
 JOIN LATERAL (SELECT target FROM habit_targets WHERE habit_id=h.id AND starts_on<=d.day ORDER BY starts_on DESC LIMIT 1) t ON true
 LEFT JOIN habit_targets n ON n.habit_id=h.id AND n.starts_on=d.day+1
 LEFT JOIN habit_totals r ON r.habit_id=h.id AND r.recorded_on=d.day
 WHERE h.account_id=$1 AND (h.archived_from IS NULL OR h.archived_from>d.day)
 ORDER BY d.day,h.id`, account, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	habits := domain.Calendar{}
	for rows.Next() {
		var date string
		var h domain.Habit
		if err := rows.Scan(&date, &h.ID, &h.Name, &h.Pillar, &h.Unit, &h.Target, &h.Total, &h.NextTarget, &h.ArchiveTomorrow); err != nil {
			return nil, err
		}
		habits[date] = append(habits[date], h)
	}
	return habits, rows.Err()
}

func (s Store) Create(ctx context.Context, account int64, date string, g domain.Goal) error {
	_, err := s.DB.ExecContext(ctx, `
 WITH created AS (INSERT INTO habits(account_id,name,pillar,unit) VALUES($1,$2,$3,$4) RETURNING id)
 INSERT INTO habit_targets(habit_id,starts_on,target) SELECT id,$5::date,$6 FROM created`,
		account, g.Name, g.Pillar, g.Unit, date, g.Target)
	return err
}

// Lock only a habit owned by this account and active on the requested date.
func (s Store) change(ctx context.Context, account, id int64, date string, write func(*sql.Tx, string, bool) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var unit string
	var archived bool
	err = tx.QueryRowContext(ctx, `
 SELECT unit,archived_from IS NOT NULL FROM habits
 WHERE account_id=$1 AND id=$2 AND (archived_from IS NULL OR archived_from>$3::date)
 AND EXISTS(SELECT 1 FROM habit_targets WHERE habit_id=$2 AND starts_on<=$3::date)
 FOR UPDATE`, account, id, date).Scan(&unit, &archived)
	if err == sql.ErrNoRows {
		return domain.Missing
	}
	if err != nil {
		return err
	}
	if err = write(tx, unit, archived); err != nil {
		return err
	}
	return tx.Commit()
}
func (s Store) Record(ctx context.Context, account, id int64, date string, total int32) error {
	return s.change(ctx, account, id, date, func(tx *sql.Tx, unit string, _ bool) error {
		if err := domain.ValidateTotal(unit, total); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO habit_totals(habit_id,recorded_on,total) VALUES($1,$2,$3)
 ON CONFLICT(habit_id,recorded_on) DO UPDATE SET total=excluded.total`, id, date, total)
		return err
	})
}
func (s Store) ChangeTarget(ctx context.Context, account, id int64, date string, target int32) error {
	return s.change(ctx, account, id, date, func(tx *sql.Tx, unit string, archived bool) error {
		if err := domain.ValidateChange(unit, archived, target); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO habit_targets(habit_id,starts_on,target) VALUES($1,$2::date+1,$3)
 ON CONFLICT(habit_id,starts_on) DO UPDATE SET target=excluded.target`, id, date, target)
		return err
	})
}
func (s Store) Archive(ctx context.Context, account, id int64, date string) error {
	return s.change(ctx, account, id, date, func(tx *sql.Tx, _ string, _ bool) error {
		_, err := tx.ExecContext(ctx, "UPDATE habits SET archived_from=$2::date+1 WHERE id=$1", id, date)
		return err
	})
}
