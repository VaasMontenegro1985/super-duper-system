package models

import "time"

type ErrorResponse struct {
	Message string `json:"message" example:"not found"`
}

type Pagination struct {
	Limit  int `json:"limit" example:"20"`
	Offset int `json:"offset" example:"0"`
	Total  int `json:"total" example:"123"`
}

type UserResponse struct {
	ID        string     `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Username  string     `json:"username" example:"demo"`
	Email     string     `json:"email" example:"demo@example.com"`
	IsActive  bool       `json:"is_active" example:"true"`
	LastLogin *time.Time `json:"last_login"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CreateUserRequest struct {
	Username string `json:"username" example:"demo"`
	Email    string `json:"email" example:"demo@example.com"`
	Password string `json:"password" example:"secret123"`
}

type UpdateUserRequest struct {
	Email    *string `json:"email"`
	IsActive *bool   `json:"is_active"`
}

type LoginRequest struct {
	Username string `json:"username" example:"demo"`
	Password string `json:"password" example:"secret123"`
}

type SystemResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Description *string   `json:"description"`
	Pronouns    *string   `json:"pronouns"`
	TotalAlters int       `json:"total_alters"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSystemRequest struct {
	UserID      string  `json:"user_id"`
	DisplayName string  `json:"display_name"`
	Description *string `json:"description"`
	Pronouns    *string `json:"pronouns"`
}

type UpdateSystemRequest struct {
	DisplayName *string `json:"display_name"`
	Description *string `json:"description"`
	Pronouns    *string `json:"pronouns"`
}

type AlterResponse struct {
	ID              string    `json:"id"`
	SystemID        string    `json:"system_id"`
	Name            string    `json:"name"`
	IsHost          bool      `json:"is_host"`
	IsActive        bool      `json:"is_active"`
	TotalSessions   int       `json:"total_sessions"`
	FrontTimeSeconds int64    `json:"front_time_seconds"`
	Notes           *string   `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateAlterRequest struct {
	SystemID string  `json:"system_id"`
	Name     string  `json:"name"`
	IsHost   *bool   `json:"is_host"`
	IsActive *bool   `json:"is_active"`
	Notes    *string `json:"notes"`
}

type UpdateAlterRequest struct {
	Name     *string `json:"name"`
	IsHost   *bool   `json:"is_host"`
	IsActive *bool   `json:"is_active"`
	Notes    *string `json:"notes"`
}

type AlterProfileResponse struct {
	AlterID     string     `json:"alter_id"`
	ApparentAge *int       `json:"apparent_age"`
	Role        *string    `json:"role"`
	Triggers    *string    `json:"triggers"`
	Traits      any        `json:"traits"`
	Color       *string    `json:"color"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type UpsertAlterProfileRequest struct {
	ApparentAge *int    `json:"apparent_age"`
	Role        *string `json:"role"`
	Triggers    *string `json:"triggers"`
	Traits      any     `json:"traits"`
	Color       *string `json:"color"`
}

type TagResponse struct {
	ID              string    `json:"id"`
	SystemID        string    `json:"system_id"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	Color           *string   `json:"color"`
	IsSystemDefined bool      `json:"is_system_defined"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateTagRequest struct {
	SystemID        string  `json:"system_id"`
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Color           *string `json:"color"`
	IsSystemDefined *bool   `json:"is_system_defined"`
}

type UpdateTagRequest struct {
	Name            *string `json:"name"`
	Description     *string `json:"description"`
	Color           *string `json:"color"`
	IsSystemDefined *bool   `json:"is_system_defined"`
}

type AlterTagResponse struct {
	AlterID   string    `json:"alter_id"`
	TagID     string    `json:"tag_id"`
	Note      *string   `json:"note"`
	AddedAt   time.Time `json:"added_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateAlterTagRequest struct {
	AlterID string  `json:"alter_id"`
	TagID   string  `json:"tag_id"`
	Note    *string `json:"note"`
}

type FrontHistoryResponse struct {
	ID              string     `json:"id"`
	AlterID         string     `json:"alter_id"`
	EnteredAt       time.Time  `json:"entered_at"`
	ExitedAt        *time.Time `json:"exited_at"`
	DurationSeconds int64      `json:"duration_seconds"`
	Source          *string    `json:"source"`
	Note            *string    `json:"note"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateFrontHistoryRequest struct {
	AlterID   string     `json:"alter_id"`
	EnteredAt time.Time  `json:"entered_at"`
	ExitedAt  *time.Time `json:"exited_at"`
	Source    *string    `json:"source"`
	Note      *string    `json:"note"`
}

type UpdateFrontHistoryRequest struct {
	EnteredAt *time.Time `json:"entered_at"`
	ExitedAt  *time.Time `json:"exited_at"`
	Source    *string    `json:"source"`
	Note      *string    `json:"note"`
}

type SettingResponse struct {
	ID          string    `json:"id"`
	SystemID    string    `json:"system_id"`
	Scope       string    `json:"scope"`
	Key         string    `json:"key"`
	Value       any       `json:"value"`
	IsSensitive bool      `json:"is_sensitive"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSettingRequest struct {
	SystemID    string `json:"system_id"`
	Scope       string `json:"scope" example:"system"`
	Key         string `json:"key" example:"timezone"`
	Value       any    `json:"value"`
	IsSensitive *bool  `json:"is_sensitive"`
}

type UpdateSettingRequest struct {
	Value       any   `json:"value"`
	IsSensitive *bool `json:"is_sensitive"`
}

type AuditLogResponse struct {
	ID           int64     `json:"id"`
	TableName    string    `json:"table_name"`
	Action       string    `json:"action"`
	RecordPK     any       `json:"record_pk"`
	OldData      any       `json:"old_data"`
	NewData      any       `json:"new_data"`
	ChangedFields any      `json:"changed_fields"`
	ActorUserID  *string   `json:"actor_user_id"`
	RequestID    *string   `json:"request_id"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type UsersListResponse struct {
	Pagination Pagination      `json:"pagination"`
	Items      []UserResponse  `json:"items"`
}

type SystemsListResponse struct {
	Pagination Pagination       `json:"pagination"`
	Items      []SystemResponse `json:"items"`
}

type AltersListResponse struct {
	Pagination Pagination      `json:"pagination"`
	Items      []AlterResponse `json:"items"`
}

type TagsListResponse struct {
	Pagination Pagination    `json:"pagination"`
	Items      []TagResponse `json:"items"`
}

type FrontHistoryListResponse struct {
	Pagination Pagination            `json:"pagination"`
	Items      []FrontHistoryResponse `json:"items"`
}

type SettingsListResponse struct {
	Pagination Pagination       `json:"pagination"`
	Items      []SettingResponse `json:"items"`
}

type AuditLogListResponse struct {
	Pagination Pagination        `json:"pagination"`
	Items      []AuditLogResponse `json:"items"`
}

type TagAnalyticsRow struct {
	TagID               string `json:"tag_id"`
	TagName             string `json:"tag_name"`
	AltersCount          int    `json:"alters_count"`
	SessionsCount        int    `json:"sessions_count"`
	TotalFrontTimeSeconds int64 `json:"total_front_time_seconds"`
}

type TagAnalyticsListResponse struct {
	Pagination Pagination        `json:"pagination"`
	Items      []TagAnalyticsRow `json:"items"`
}

type BatchImportFrontHistoryItem struct {
	AlterID   string     `json:"alter_id"`
	EnteredAt time.Time  `json:"entered_at"`
	ExitedAt  *time.Time `json:"exited_at"`
	Source    *string    `json:"source"`
	Note      *string    `json:"note"`
}

type BatchImportRequest struct {
	ContinueOnError bool                        `json:"continue_on_error" example:"true"`
	Items           []BatchImportFrontHistoryItem `json:"items"`
}

type BatchImportError struct {
	Index   int    `json:"index" example:"0"`
	Message string `json:"message" example:"foreign key violation"`
}

type BatchImportResponse struct {
	Inserted int               `json:"inserted" example:"10"`
	Failed   int               `json:"failed" example:"2"`
	Errors   []BatchImportError `json:"errors"`
}


