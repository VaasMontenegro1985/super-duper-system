package gin

import (
	"super-duper-system-try-2/docs/models"
	"super-duper-system-try-2/internal/domain"
)

func mapUserToResponse(u domain.User) models.UserResponse {
	return models.UserResponse{
		ID:        u.ID.String(),
		Username:  u.Username,
		Email:     u.Email,
		IsActive:  u.IsActive,
		LastLogin: u.LastLogin,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func mapSystemToResponse(s domain.System) models.SystemResponse {
	return models.SystemResponse{
		ID:          s.ID.String(),
		UserID:      s.UserID.String(),
		DisplayName: s.DisplayName,
		Description: s.Description,
		Pronouns:    s.Pronouns,
		TotalAlters: s.TotalAlters,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func mapAlterToResponse(a domain.Alter) models.AlterResponse {
	return models.AlterResponse{
		ID:               a.ID.String(),
		SystemID:         a.SystemID.String(),
		Name:             a.Name,
		IsHost:           a.IsHost,
		IsActive:         a.IsActive,
		TotalSessions:    a.TotalSessions,
		FrontTimeSeconds: a.FrontTimeSeconds,
		Notes:            a.Notes,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}
}

func mapAlterProfileToResponse(p domain.AlterProfile) models.AlterProfileResponse {
	return models.AlterProfileResponse{
		AlterID:     p.AlterID.String(),
		ApparentAge: p.ApparentAge,
		Role:        p.Role,
		Triggers:    p.Triggers,
		Traits:      p.Traits,
		Color:       p.Color,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func mapTagToResponse(t domain.Tag) models.TagResponse {
	return models.TagResponse{
		ID:              t.ID.String(),
		SystemID:        t.SystemID.String(),
		Name:            t.Name,
		Description:     t.Description,
		Color:           t.Color,
		IsSystemDefined: t.IsSystemDefined,
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
}

func mapAlterTagToResponse(at domain.AlterTag) models.AlterTagResponse {
	return models.AlterTagResponse{
		AlterID:   at.AlterID.String(),
		TagID:     at.TagID.String(),
		Note:      at.Note,
		AddedAt:   at.AddedAt,
		CreatedAt: at.CreatedAt,
		UpdatedAt: at.UpdatedAt,
	}
}

func mapFrontHistoryToResponse(fh domain.FrontHistory) models.FrontHistoryResponse {
	return models.FrontHistoryResponse{
		ID:              fh.ID.String(),
		AlterID:         fh.AlterID.String(),
		EnteredAt:       fh.EnteredAt,
		ExitedAt:        fh.ExitedAt,
		DurationSeconds: fh.DurationSeconds,
		Source:          fh.Source,
		Note:            fh.Note,
		CreatedAt:       fh.CreatedAt,
		UpdatedAt:       fh.UpdatedAt,
	}
}

func mapSettingToResponse(s domain.Setting) models.SettingResponse {
	return models.SettingResponse{
		ID:          s.ID.String(),
		SystemID:    s.SystemID.String(),
		Scope:       s.Scope,
		Key:         s.Key,
		Value:       s.Value,
		IsSensitive: s.IsSensitive,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func mapAuditLogToResponse(a domain.AuditLog) models.AuditLogResponse {
	var actor *string
	if a.ActorUserID != nil {
		s := a.ActorUserID.String()
		actor = &s
	}
	return models.AuditLogResponse{
		ID:            a.ID,
		TableName:     a.TableName,
		Action:        a.Action,
		RecordPK:      a.RecordPK,
		OldData:       a.OldData,
		NewData:       a.NewData,
		ChangedFields: a.ChangedFields,
		ActorUserID:   actor,
		RequestID:     a.RequestID,
		OccurredAt:    a.OccurredAt,
	}
}


