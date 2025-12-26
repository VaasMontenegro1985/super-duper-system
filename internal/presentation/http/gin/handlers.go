package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"super-duper-system-try-2/docs/models"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

// -----------------------------
// Users
// -----------------------------

// @Summary Create user
// @Tags users
// @Accept json
// @Produce json
// @Param body body models.CreateUserRequest true "Create user"
// @Success 201 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/users [post]
func (h apiHandlers) createUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	u, err := h.users.Create(c.Request.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapUserToResponse(u))
}

// @Summary Login
// @Tags users
// @Accept json
// @Produce json
// @Param body body models.LoginRequest true "Login"
// @Success 200 {object} models.UserResponse
// @Failure 401 {object} models.ErrorResponse
// @Router /api/v1/users/login [post]
func (h apiHandlers) login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrUnauthorized)
		return
	}
	u, err := h.users.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapUserToResponse(u))
}

// @Summary List users
// @Tags users
// @Produce json
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.UsersListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/users [get]
func (h apiHandlers) listUsers(c *gin.Context) {
	p := parsePagination(c)
	items, total, err := h.users.List(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.UsersListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.UserResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapUserToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get user
// @Tags users
// @Produce json
// @Param id path string true "user id"
// @Success 200 {object} models.UserResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h apiHandlers) getUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	u, err := h.users.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapUserToResponse(u))
}

// @Summary Update user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "user id"
// @Param body body models.UpdateUserRequest true "Update user"
// @Success 200 {object} models.UserResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/users/{id} [put]
func (h apiHandlers) updateUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	u, err := h.users.Update(c.Request.Context(), id, application.UserPatch{Email: req.Email, IsActive: req.IsActive})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapUserToResponse(u))
}

// @Summary Delete user
// @Tags users
// @Param id path string true "user id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/users/{id} [delete]
func (h apiHandlers) deleteUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.users.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// Systems
// -----------------------------

// @Summary Create system
// @Tags systems
// @Accept json
// @Produce json
// @Param body body models.CreateSystemRequest true "Create system"
// @Success 201 {object} models.SystemResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/systems [post]
func (h apiHandlers) createSystem(c *gin.Context) {
	var req models.CreateSystemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	s, err := h.systems.Create(c.Request.Context(), userID, req.DisplayName, req.Description, req.Pronouns)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapSystemToResponse(s))
}

// @Summary List systems
// @Tags systems
// @Produce json
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.SystemsListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems [get]
func (h apiHandlers) listSystems(c *gin.Context) {
	p := parsePagination(c)
	items, total, err := h.systems.List(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.SystemsListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.SystemResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapSystemToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get system
// @Tags systems
// @Produce json
// @Param id path string true "system id"
// @Success 200 {object} models.SystemResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id} [get]
func (h apiHandlers) getSystem(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	s, err := h.systems.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapSystemToResponse(s))
}

// @Summary Update system
// @Tags systems
// @Accept json
// @Produce json
// @Param id path string true "system id"
// @Param body body models.UpdateSystemRequest true "Update system"
// @Success 200 {object} models.SystemResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id} [put]
func (h apiHandlers) updateSystem(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateSystemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	s, err := h.systems.Update(c.Request.Context(), id, application.SystemPatch{
		DisplayName: req.DisplayName,
		Description: req.Description,
		Pronouns:    req.Pronouns,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapSystemToResponse(s))
}

// @Summary Delete system
// @Tags systems
// @Param id path string true "system id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id} [delete]
func (h apiHandlers) deleteSystem(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.systems.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// Alters
// -----------------------------

// @Summary Create alter
// @Tags alters
// @Accept json
// @Produce json
// @Param body body models.CreateAlterRequest true "Create alter"
// @Success 201 {object} models.AlterResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/alters [post]
func (h apiHandlers) createAlter(c *gin.Context) {
	var req models.CreateAlterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	systemID, err := uuid.Parse(req.SystemID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	a, err := h.alters.Create(c.Request.Context(), systemID, req.Name, req.IsHost, req.IsActive, req.Notes)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapAlterToResponse(a))
}

// @Summary List alters by system
// @Tags alters
// @Produce json
// @Param id path string true "system id"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.AltersListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id}/alters [get]
func (h apiHandlers) listAltersBySystem(c *gin.Context) {
	systemID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p := parsePagination(c)
	items, total, err := h.alters.ListBySystem(c.Request.Context(), systemID, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.AltersListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.AlterResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapAlterToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get alter
// @Tags alters
// @Produce json
// @Param id path string true "alter id"
// @Success 200 {object} models.AlterResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id} [get]
func (h apiHandlers) getAlter(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	a, err := h.alters.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAlterToResponse(a))
}

// @Summary Update alter
// @Tags alters
// @Accept json
// @Produce json
// @Param id path string true "alter id"
// @Param body body models.UpdateAlterRequest true "Update alter"
// @Success 200 {object} models.AlterResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id} [put]
func (h apiHandlers) updateAlter(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateAlterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	a, err := h.alters.Update(c.Request.Context(), id, application.AlterPatch{
		Name:     req.Name,
		IsHost:   req.IsHost,
		IsActive: req.IsActive,
		Notes:    req.Notes,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAlterToResponse(a))
}

// @Summary Delete alter
// @Tags alters
// @Param id path string true "alter id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id} [delete]
func (h apiHandlers) deleteAlter(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.alters.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// AlterProfile
// -----------------------------

// @Summary Get alter profile
// @Tags alter_profiles
// @Produce json
// @Param id path string true "alter id"
// @Success 200 {object} models.AlterProfileResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/profile [get]
func (h apiHandlers) getAlterProfile(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p, err := h.alterProfile.Get(c.Request.Context(), alterID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAlterProfileToResponse(p))
}

// @Summary Upsert alter profile
// @Tags alter_profiles
// @Accept json
// @Produce json
// @Param id path string true "alter id"
// @Param body body models.UpsertAlterProfileRequest true "Upsert profile"
// @Success 200 {object} models.AlterProfileResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/profile [put]
func (h apiHandlers) upsertAlterProfile(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpsertAlterProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	p, err := h.alterProfile.Upsert(c.Request.Context(), alterID, req.ApparentAge, req.Role, req.Triggers, req.Traits, req.Color)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAlterProfileToResponse(p))
}

// @Summary Delete alter profile
// @Tags alter_profiles
// @Param id path string true "alter id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/profile [delete]
func (h apiHandlers) deleteAlterProfile(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.alterProfile.Delete(c.Request.Context(), alterID); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// Tags
// -----------------------------

// @Summary Create tag
// @Tags tags
// @Accept json
// @Produce json
// @Param body body models.CreateTagRequest true "Create tag"
// @Success 201 {object} models.TagResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/tags [post]
func (h apiHandlers) createTag(c *gin.Context) {
	var req models.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	systemID, err := uuid.Parse(req.SystemID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	t, err := h.tags.Create(c.Request.Context(), systemID, req.Name, req.Description, req.Color, req.IsSystemDefined)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapTagToResponse(t))
}

// @Summary List tags by system
// @Tags tags
// @Produce json
// @Param id path string true "system id"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.TagsListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id}/tags [get]
func (h apiHandlers) listTagsBySystem(c *gin.Context) {
	systemID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p := parsePagination(c)
	items, total, err := h.tags.ListBySystem(c.Request.Context(), systemID, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.TagsListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.TagResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapTagToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get tag
// @Tags tags
// @Produce json
// @Param id path string true "tag id"
// @Success 200 {object} models.TagResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/tags/{id} [get]
func (h apiHandlers) getTag(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.tags.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapTagToResponse(t))
}

// @Summary Update tag
// @Tags tags
// @Accept json
// @Produce json
// @Param id path string true "tag id"
// @Param body body models.UpdateTagRequest true "Update tag"
// @Success 200 {object} models.TagResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/tags/{id} [put]
func (h apiHandlers) updateTag(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	t, err := h.tags.Update(c.Request.Context(), id, application.TagPatch{
		Name:            req.Name,
		Description:     req.Description,
		Color:           req.Color,
		IsSystemDefined: req.IsSystemDefined,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapTagToResponse(t))
}

// @Summary Delete tag
// @Tags tags
// @Param id path string true "tag id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/tags/{id} [delete]
func (h apiHandlers) deleteTag(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.tags.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Tags analytics
// @Tags analytics
// @Produce json
// @Param id path string true "system id"
// @Param from query string false "RFC3339"
// @Param to query string false "RFC3339"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.TagAnalyticsListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id}/tags/analytics [get]
func (h apiHandlers) tagAnalytics(c *gin.Context) {
	systemID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	from, ok := parseTimeQuery(c, "from")
	if !ok {
		return
	}
	to, ok := parseTimeQuery(c, "to")
	if !ok {
		return
	}
	p := parsePagination(c)
	rows, total, err := h.tags.AnalyticsBySystem(c.Request.Context(), systemID, from, to, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.TagAnalyticsListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.TagAnalyticsRow, 0, len(rows)),
	}
	for _, r := range rows {
		resp.Items = append(resp.Items, models.TagAnalyticsRow{
			TagID:               r.TagID.String(),
			TagName:             r.TagName,
			AltersCount:          r.AltersCount,
			SessionsCount:        r.SessionsCount,
			TotalFrontTimeSeconds: r.TotalFrontTimeSeconds,
		})
	}
	c.JSON(http.StatusOK, resp)
}

// -----------------------------
// AlterTags
// -----------------------------

// @Summary Create alter tag
// @Tags alter_tags
// @Accept json
// @Produce json
// @Param id path string true "alter id"
// @Param body body models.CreateAlterTagRequest true "Create alter tag"
// @Success 201 {object} models.AlterTagResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/tags [post]
func (h apiHandlers) createAlterTag(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.CreateAlterTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	tagID, err := uuid.Parse(req.TagID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	at, err := h.alterTags.Create(c.Request.Context(), alterID, tagID, req.Note)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapAlterTagToResponse(at))
}

// @Summary List alter tags by alter
// @Tags alter_tags
// @Produce json
// @Param id path string true "alter id"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} map[string]any
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/tags [get]
func (h apiHandlers) listAlterTagsByAlter(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p := parsePagination(c)
	items, total, err := h.alterTags.ListByAlter(c.Request.Context(), alterID, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	out := make([]models.AlterTagResponse, 0, len(items))
	for _, it := range items {
		out = append(out, mapAlterTagToResponse(it))
	}
	c.JSON(http.StatusOK, gin.H{
		"pagination": models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		"items":      out,
	})
}

// @Summary Get alter tag
// @Tags alter_tags
// @Produce json
// @Param id path string true "alter id"
// @Param tag_id path string true "tag id"
// @Success 200 {object} models.AlterTagResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/tags/{tag_id} [get]
func (h apiHandlers) getAlterTag(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	tagID, ok := parseUUIDParam(c, "tag_id")
	if !ok {
		return
	}
	at, err := h.alterTags.Get(c.Request.Context(), alterID, tagID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAlterTagToResponse(at))
}

// @Summary Delete alter tag
// @Tags alter_tags
// @Param id path string true "alter id"
// @Param tag_id path string true "tag id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/tags/{tag_id} [delete]
func (h apiHandlers) deleteAlterTag(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	tagID, ok := parseUUIDParam(c, "tag_id")
	if !ok {
		return
	}
	if err := h.alterTags.Delete(c.Request.Context(), alterID, tagID); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// FrontHistory
// -----------------------------

// @Summary Create front history session
// @Tags front_history
// @Accept json
// @Produce json
// @Param body body models.CreateFrontHistoryRequest true "Create front history"
// @Success 201 {object} models.FrontHistoryResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/front-history [post]
func (h apiHandlers) createFrontHistory(c *gin.Context) {
	var req models.CreateFrontHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	alterID, err := uuid.Parse(req.AlterID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	fh, err := h.frontHistory.Create(c.Request.Context(), alterID, req.EnteredAt.UTC(), req.ExitedAt, req.Source, req.Note)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapFrontHistoryToResponse(fh))
}

// @Summary List front history by alter
// @Tags front_history
// @Produce json
// @Param id path string true "alter id"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.FrontHistoryListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/alters/{id}/front-history [get]
func (h apiHandlers) listFrontHistoryByAlter(c *gin.Context) {
	alterID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p := parsePagination(c)
	items, total, err := h.frontHistory.ListByAlter(c.Request.Context(), alterID, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.FrontHistoryListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.FrontHistoryResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapFrontHistoryToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get front history
// @Tags front_history
// @Produce json
// @Param id path string true "front_history id"
// @Success 200 {object} models.FrontHistoryResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/front-history/{id} [get]
func (h apiHandlers) getFrontHistory(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	fh, err := h.frontHistory.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapFrontHistoryToResponse(fh))
}

// @Summary Update front history
// @Tags front_history
// @Accept json
// @Produce json
// @Param id path string true "front_history id"
// @Param body body models.UpdateFrontHistoryRequest true "Update front history"
// @Success 200 {object} models.FrontHistoryResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/front-history/{id} [put]
func (h apiHandlers) updateFrontHistory(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateFrontHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	fh, err := h.frontHistory.Update(c.Request.Context(), id, application.UpdateFrontHistoryInput{
		EnteredAt: req.EnteredAt,
		ExitedAt:  req.ExitedAt,
		Source:    req.Source,
		Note:      req.Note,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapFrontHistoryToResponse(fh))
}

// @Summary Delete front history
// @Tags front_history
// @Param id path string true "front_history id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/front-history/{id} [delete]
func (h apiHandlers) deleteFrontHistory(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.frontHistory.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// Settings
// -----------------------------

// @Summary Create setting
// @Tags settings
// @Accept json
// @Produce json
// @Param body body models.CreateSettingRequest true "Create setting"
// @Success 201 {object} models.SettingResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/settings [post]
func (h apiHandlers) createSetting(c *gin.Context) {
	var req models.CreateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	systemID, err := uuid.Parse(req.SystemID)
	if err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	s, err := h.settings.Create(c.Request.Context(), systemID, req.Scope, req.Key, req.Value, req.IsSensitive)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapSettingToResponse(s))
}

// @Summary List settings by system
// @Tags settings
// @Produce json
// @Param id path string true "system id"
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.SettingsListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/systems/{id}/settings [get]
func (h apiHandlers) listSettingsBySystem(c *gin.Context) {
	systemID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	p := parsePagination(c)
	items, total, err := h.settings.ListBySystem(c.Request.Context(), systemID, p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.SettingsListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.SettingResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapSettingToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// @Summary Get setting
// @Tags settings
// @Produce json
// @Param id path string true "setting id"
// @Success 200 {object} models.SettingResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/settings/{id} [get]
func (h apiHandlers) getSetting(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	s, err := h.settings.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapSettingToResponse(s))
}

// @Summary Update setting
// @Tags settings
// @Accept json
// @Produce json
// @Param id path string true "setting id"
// @Param body body models.UpdateSettingRequest true "Update setting"
// @Success 200 {object} models.SettingResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/settings/{id} [put]
func (h apiHandlers) updateSetting(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req models.UpdateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}
	s, err := h.settings.Update(c.Request.Context(), id, req.Value, req.IsSensitive)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapSettingToResponse(s))
}

// @Summary Delete setting
// @Tags settings
// @Param id path string true "setting id"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/settings/{id} [delete]
func (h apiHandlers) deleteSetting(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.settings.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// -----------------------------
// Audit log
// -----------------------------

// @Summary List audit log
// @Tags audit_log
// @Produce json
// @Param limit query int false "limit"
// @Param offset query int false "offset"
// @Success 200 {object} models.AuditLogListResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /api/v1/audit-log [get]
func (h apiHandlers) listAuditLog(c *gin.Context) {
	p := parsePagination(c)
	items, total, err := h.audit.List(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ensureOffsetExists(c, total, p.Offset) {
		return
	}
	resp := models.AuditLogListResponse{
		Pagination: models.Pagination{Limit: p.Limit, Offset: p.Offset, Total: total},
		Items:      make([]models.AuditLogResponse, 0, len(items)),
	}
	for _, it := range items {
		resp.Items = append(resp.Items, mapAuditLogToResponse(it))
	}
	c.JSON(http.StatusOK, resp)
}

// -----------------------------
// Batch import
// -----------------------------

// @Summary Batch import front history
// @Tags batch_import
// @Accept json
// @Produce json
// @Param body body models.BatchImportRequest true "Batch import"
// @Success 200 {object} models.BatchImportResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Router /api/v1/batch-import/front-history [post]
func (h apiHandlers) batchImportFrontHistory(c *gin.Context) {
	var req models.BatchImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, application.ErrBadRequest)
		return
	}

	items := make([]domain.FrontHistory, 0, len(req.Items))
	respErrs := make([]models.BatchImportError, 0)

	for i, it := range req.Items {
		aid, err := uuid.Parse(it.AlterID)
		if err != nil {
			if !req.ContinueOnError {
				writeError(c, application.ErrBadRequest)
				return
			}
			respErrs = append(respErrs, models.BatchImportError{Index: i, Message: "bad alter_id"})
			continue
		}
		dur, err := application.ComputeDurationSeconds(it.EnteredAt.UTC(), it.ExitedAt)
		if err != nil {
			if !req.ContinueOnError {
				writeError(c, err)
				return
			}
			respErrs = append(respErrs, models.BatchImportError{Index: i, Message: "invalid timestamps"})
			continue
		}
		items = append(items, domain.FrontHistory{
			ID:              uuid.New(),
			AlterID:         aid,
			EnteredAt:       it.EnteredAt.UTC(),
			ExitedAt:        it.ExitedAt,
			DurationSeconds: dur,
			Source:          it.Source,
			Note:            it.Note,
		})
	}

	inserted, failed, errs, err := h.frontHistory.BatchImport(c.Request.Context(), items, req.ContinueOnError)
	if err != nil {
		writeError(c, err)
		return
	}

	for _, be := range errs {
		msg := "error"
		switch be.Err {
		case application.ErrConflict:
			msg = "conflict"
		case application.ErrBadRequest:
			msg = "bad request"
		case application.ErrNotFound:
			msg = "not found"
		}
		respErrs = append(respErrs, models.BatchImportError{Index: be.Index, Message: msg})
	}

	c.JSON(http.StatusOK, models.BatchImportResponse{
		Inserted: inserted,
		Failed:   failed + (len(req.Items) - len(items)),
		Errors:   respErrs,
	})
}


