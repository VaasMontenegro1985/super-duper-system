package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/infrastructure/repository/postgres"
)

// @title Plurality System API
// @version 1.0
// @description Information system for DID/Plurality tracking (Alters and front sessions).
// @BasePath /
func registerRoutes(api *gin.RouterGroup, deps RouterDeps) {
	v1 := api.Group("/v1")
	{
		h := newAPI(deps.DB)

		v1.POST("/users", h.createUser)
		v1.POST("/users/login", h.login)
		v1.GET("/users", h.listUsers)
		v1.GET("/users/:id", h.getUser)
		v1.PUT("/users/:id", h.updateUser)
		v1.DELETE("/users/:id", h.deleteUser)

		v1.POST("/systems", h.createSystem)
		v1.GET("/systems", h.listSystems)
		v1.GET("/systems/:id", h.getSystem)
		v1.PUT("/systems/:id", h.updateSystem)
		v1.DELETE("/systems/:id", h.deleteSystem)

		v1.POST("/alters", h.createAlter)
		v1.GET("/systems/:id/alters", h.listAltersBySystem)
		v1.GET("/alters/:id", h.getAlter)
		v1.PUT("/alters/:id", h.updateAlter)
		v1.DELETE("/alters/:id", h.deleteAlter)

		v1.GET("/alters/:id/profile", h.getAlterProfile)
		v1.PUT("/alters/:id/profile", h.upsertAlterProfile)
		v1.DELETE("/alters/:id/profile", h.deleteAlterProfile)

		v1.POST("/tags", h.createTag)
		v1.GET("/systems/:id/tags", h.listTagsBySystem)
		v1.GET("/tags/:id", h.getTag)
		v1.PUT("/tags/:id", h.updateTag)
		v1.DELETE("/tags/:id", h.deleteTag)

		v1.GET("/systems/:id/tags/analytics", h.tagAnalytics)

		v1.POST("/alters/:id/tags", h.createAlterTag)
		v1.GET("/alters/:id/tags", h.listAlterTagsByAlter)
		v1.GET("/alters/:id/tags/:tag_id", h.getAlterTag)
		v1.DELETE("/alters/:id/tags/:tag_id", h.deleteAlterTag)

		v1.POST("/front-history", h.createFrontHistory)
		v1.GET("/alters/:id/front-history", h.listFrontHistoryByAlter)
		v1.GET("/front-history/:id", h.getFrontHistory)
		v1.PUT("/front-history/:id", h.updateFrontHistory)
		v1.DELETE("/front-history/:id", h.deleteFrontHistory)

		v1.POST("/settings", h.createSetting)
		v1.GET("/systems/:id/settings", h.listSettingsBySystem)
		v1.GET("/settings/:id", h.getSetting)
		v1.PUT("/settings/:id", h.updateSetting)
		v1.DELETE("/settings/:id", h.deleteSetting)

		v1.GET("/audit-log", h.listAuditLog)

		v1.POST("/batch-import/front-history", h.batchImportFrontHistory)
	}

	v1.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

type apiHandlers struct {
	users        application.UserUseCase
	systems      application.SystemUseCase
	alters       application.AlterUseCase
	alterProfile application.AlterProfileUseCase
	tags         application.TagUseCase
	alterTags    application.AlterTagUseCase
	frontHistory application.FrontHistoryUseCase
	settings     application.SettingUseCase
	audit        application.AuditLogUseCase
}

func newAPI(db *sqlx.DB) apiHandlers {
	return apiHandlers{
		users: application.UserUseCase{Repo: postgres.UserRepository{DB: db}},
		systems: application.SystemUseCase{Repo: postgres.SystemRepository{DB: db}},
		alters: application.AlterUseCase{Repo: postgres.AlterRepository{DB: db}},
		alterProfile: application.AlterProfileUseCase{Repo: postgres.AlterProfileRepository{DB: db}},
		tags: application.TagUseCase{Repo: postgres.TagRepository{DB: db}},
		alterTags: application.AlterTagUseCase{Repo: postgres.AlterTagRepository{DB: db}},
		frontHistory: application.FrontHistoryUseCase{Repo: postgres.FrontHistoryRepository{DB: db}},
		settings: application.SettingUseCase{Repo: postgres.SettingRepository{DB: db}},
		audit: application.AuditLogUseCase{Repo: postgres.AuditLogRepository{DB: db}},
	}
}


