package http

import (
	"legal-agency/backend/internal/auth"
	"legal-agency/backend/internal/rbac"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// NewRouter wires all routes.
func NewRouter(api *API) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(RequestID())
	r.Use(AccessLog())
	r.MaxMultipartMemory = 32 << 20

	r.Use(cors.New(cors.Config{
		AllowOrigins:     api.Cfg.CORSAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "X-Request-ID"},
		AllowCredentials: true,
	}))

	authH := NewAuthHandler(api.Cfg, api.DB)

	apiGrp := r.Group("/api")
	{
		a := apiGrp.Group("/auth")
		a.POST("/login", LoginRateLimit(10, time.Minute), authH.Login)
		a.POST("/register", LoginRateLimit(5, time.Minute), authH.Register)
		a.POST("/verify-email", LoginRateLimit(10, time.Minute), authH.VerifyEmail)
		a.POST("/refresh", authH.Refresh)
	}

	protected := apiGrp.Group("")
	protected.Use(rbac.RequireAuth(api.Cfg, api.DB))
	{
		protected.POST("/auth/logout", authH.Logout)

		protected.GET("/me", api.Me)
		protected.PUT("/me/password", api.MeChangePassword)
		protected.GET("/search", api.GlobalSearch)

		protected.GET("/roles", rbac.RequireRole(auth.RoleAdmin), api.RolesList)

		protected.GET("/users", rbac.RequireRole(auth.RoleAdmin), api.UsersList)
		protected.POST("/users", rbac.RequireRole(auth.RoleAdmin), api.UsersCreate)
		protected.GET("/users/:id", rbac.RequireRole(auth.RoleAdmin), api.UsersGet)
		protected.PUT("/users/:id", rbac.RequireRole(auth.RoleAdmin), api.UsersUpdate)
		protected.PUT("/users/:id/toggle", rbac.RequireRole(auth.RoleAdmin), api.UsersToggle)
		protected.POST("/users/:id/reset-password", rbac.RequireRole(auth.RoleAdmin), api.UsersResetPassword)

		protected.GET("/admin/staff-registrations", rbac.RequireRole(auth.RoleAdmin), api.StaffRegistrationsPending)
		protected.POST("/admin/staff-registrations/:id/approve", rbac.RequireRole(auth.RoleAdmin), api.StaffRegistrationApprove)
		protected.DELETE("/admin/staff-registrations/:id", rbac.RequireRole(auth.RoleAdmin), api.StaffRegistrationReject)

		protected.GET("/clients", api.ClientsList)
		protected.POST("/clients", api.ClientsCreate)
		protected.GET("/clients/:id/files", api.ClientFilesList)
		protected.GET("/clients/:id", api.ClientsGet)
		protected.PUT("/clients/:id", api.ClientsUpdate)
		protected.DELETE("/clients/:id", api.ClientsDelete)

		protected.GET("/cases", api.CasesList)
		protected.POST("/cases", api.CasesCreate)
		protected.GET("/cases/:id/files", api.CaseFilesList)
		protected.GET("/cases/:id", api.CasesGet)
		protected.GET("/cases/:id/workflow", api.CaseWorkflow)
		protected.GET("/cases/:id/documents", api.CaseDocumentsList)
		protected.PUT("/cases/:id", api.CasesUpdate)
		protected.DELETE("/cases/:id", api.CasesDelete)

		protected.GET("/event-types", api.EventTypesList)
		protected.GET("/cases/:id/events", api.EventsList)
		protected.POST("/cases/:id/events", api.EventsCreate)
		protected.PUT("/events/:id", api.EventsUpdate)
		protected.DELETE("/events/:id", api.EventsDelete)

		protected.POST("/files/upload", api.FileUpload)
		protected.GET("/files/:id/download", api.FileDownload)

		protected.POST("/documents/generate", api.DocumentsGenerate)
		protected.GET("/documents/status/:task_id", api.DocumentsStatus)
		protected.GET("/documents/download/:task_id", api.DocumentsDownload)

		protected.GET("/templates", rbac.RequireRole(auth.RoleAdmin), api.TemplatesList)
		protected.GET("/templates/:id", rbac.RequireRole(auth.RoleAdmin), api.TemplatesGet)
		protected.POST("/templates", rbac.RequireRole(auth.RoleAdmin), api.TemplatesCreate)
		protected.PUT("/templates/:id", rbac.RequireRole(auth.RoleAdmin), api.TemplatesUpdate)
		protected.DELETE("/templates/:id", rbac.RequireRole(auth.RoleAdmin), api.TemplatesDelete)

		protected.GET("/audit", rbac.RequireRole(auth.RoleAdmin), api.AuditList)
		protected.GET("/audit/export/xlsx", rbac.RequireRole(auth.RoleAdmin), api.AuditExportXLSX)

		protected.GET("/settings", rbac.RequireRole(auth.RoleAdmin), api.SettingsGet)
		protected.PUT("/settings", rbac.RequireRole(auth.RoleAdmin), api.SettingsPut)

		protected.GET("/admin/pdf-queue", rbac.RequireRole(auth.RoleAdmin), api.AdminPDFQueueStats)
		protected.GET("/admin/document-tasks", rbac.RequireRole(auth.RoleAdmin), api.AdminDocumentTasksList)
		protected.POST("/admin/document-tasks/:task_id/retry", rbac.RequireRole(auth.RoleAdmin), api.AdminDocumentTaskRetry)

		protected.GET("/dashboard/stats", api.DashboardStats)
		protected.GET("/dashboard/my-cases", api.DashboardMyCases)
		protected.GET("/dashboard/hearings", api.DashboardHearings)

		protected.GET("/notifications", api.NotificationsList)
		protected.PUT("/notifications/:id/read", api.NotificationsRead)
		protected.PUT("/notifications/read-all", api.NotificationsReadAll)
	}

	r.GET("/health", api.Health)
	r.GET("/healthz", api.Health)
	r.GET("/readyz", api.Ready)
	r.GET("/ws", api.ServeWS)

	return r
}
