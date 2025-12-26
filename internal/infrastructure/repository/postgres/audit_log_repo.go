package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type AuditLogRepository struct {
	DB *sqlx.DB
}

type auditLogRow struct {
	ID            int64      `db:"id"`
	TableName     string     `db:"table_name"`
	Action        string     `db:"action"`
	RecordPK      []byte     `db:"record_pk"`
	OldData       []byte     `db:"old_data"`
	NewData       []byte     `db:"new_data"`
	ChangedFields []byte     `db:"changed_fields"`
	ActorUserID   *uuid.UUID `db:"actor_user_id"`
	RequestID     *string    `db:"request_id"`
	OccurredAt    time.Time  `db:"occurred_at"`
}

func (r AuditLogRepository) List(ctx context.Context, p application.Pagination) ([]domain.AuditLog, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.audit_log`); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT id, table_name, action, record_pk::jsonb, old_data::jsonb, new_data::jsonb, changed_fields::jsonb,
       actor_user_id, request_id, occurred_at
FROM public.audit_log
ORDER BY occurred_at DESC
LIMIT $1 OFFSET $2`
	rows := make([]auditLogRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.AuditLog, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapAuditLog(rr))
	}
	return out, total, nil
}

func mapAuditLog(rw auditLogRow) domain.AuditLog {
	var pk, oldD, newD, changed any
	if len(rw.RecordPK) > 0 {
		_ = json.Unmarshal(rw.RecordPK, &pk)
	}
	if len(rw.OldData) > 0 {
		_ = json.Unmarshal(rw.OldData, &oldD)
	}
	if len(rw.NewData) > 0 {
		_ = json.Unmarshal(rw.NewData, &newD)
	}
	if len(rw.ChangedFields) > 0 {
		_ = json.Unmarshal(rw.ChangedFields, &changed)
	}
	var actor *uuid.UUID
	if rw.ActorUserID != nil {
		tmp := *rw.ActorUserID
		actor = &tmp
	}
	return domain.AuditLog{
		ID:            rw.ID,
		TableName:     rw.TableName,
		Action:        rw.Action,
		RecordPK:      pk,
		OldData:       oldD,
		NewData:       newD,
		ChangedFields: changed,
		ActorUserID:   actor,
		RequestID:     rw.RequestID,
		OccurredAt:    rw.OccurredAt,
	}
}


