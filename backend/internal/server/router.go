// Package server assembles the Gin router and runs the HTTP server.
package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/edberto/motoclub-backend/internal/auth"
	"github.com/edberto/motoclub-backend/internal/domain"
	"github.com/edberto/motoclub-backend/internal/handler"
	"github.com/edberto/motoclub-backend/internal/middleware"
)

// NewRouter builds the full route table with its middleware chain.
func NewRouter(h *handler.Handlers, jwtMgr auth.JWTManager, revocations middleware.RevocationChecker, logger *slog.Logger, allowedOrigins []string, uploadDir string) *gin.Engine {
	r := gin.New()
	if err := middleware.TrustLocalProxies(r); err != nil {
		panic(err) // the list is fixed, so this is a programming error
	}
	r.Use(middleware.RequestLogger(logger), gin.Recovery(), middleware.CORS(allowedOrigins))
	r.HandleMethodNotAllowed = true

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	// Public endpoints.
	r.POST("/register", h.Auth.Register)
	r.POST("/login", h.Auth.Login)
	r.POST("/refresh", h.Auth.Refresh)
	r.POST("/uploads", middleware.RateLimit(1, 5), h.Upload.Create)
	r.Static("/uploads", uploadDir)

	// Public reads with optional auth: anonymous callers get only public items;
	// any authenticated caller gets everything (so admins see their drafts).
	publicRead := r.Group("/", middleware.OptionalAuth(jwtMgr, revocations))
	publicRead.GET("/gallery", h.Gallery.List)
	publicRead.GET("/events", h.Event.List)
	publicRead.GET("/event/:id", h.Event.Get)
	publicRead.GET("/announcements", h.Announcement.List)

	// Landing-page content: public read, admin write.
	r.GET("/site-content", h.SiteContent.Get)

	// Authenticated endpoints available to any role, including visitors
	// (registered-but-unapproved members).
	authed := r.Group("/", middleware.JWTAuth(jwtMgr, revocations))
	authed.POST("/logout", h.Auth.Logout)
	authed.GET("/members/:id/profile",
		middleware.RequireSelfOrRole(domain.RoleAdmin, domain.RoleSuperadmin), h.Member.GetProfile)
	authed.PUT("/members/:id/profile",
		middleware.RequireSelfOrRole(domain.RoleAdmin, domain.RoleSuperadmin), h.Member.UpdateProfile)
	// No roles listed: members change their own photo only.
	authed.PUT("/members/:id/photo", middleware.RequireSelfOrRole(), h.Member.UpdatePhoto)

	// Admin + superadmin endpoints.
	admin := authed.Group("/", middleware.RequireRole(domain.RoleAdmin, domain.RoleSuperadmin))
	admin.GET("/members/registration/count", h.Member.GetRegistrationCount)
	admin.GET("/members/registration", h.Member.ListRegistrations)
	admin.GET("/members/count", h.Member.GetCount)
	admin.GET("/members", h.Member.ListMembers)
	admin.POST("/members/:id/status", h.Member.SetStatus)
	admin.POST("/members/:id/extend", h.Member.ExtendMembership)
	admin.PUT("/members/:id/expiry", h.Member.SetExpiry)
	admin.DELETE("/members/:id", h.Member.Delete)

	admin.GET("/events/count", h.Event.Count)
	admin.POST("/events", h.Event.Create)
	admin.PUT("/events/:id", h.Event.Update)
	admin.DELETE("/events/:id", h.Event.Delete)

	admin.POST("/gallery", h.Gallery.Create)
	admin.PUT("/gallery/:id", h.Gallery.Update)
	admin.DELETE("/gallery/:id", h.Gallery.Delete)

	admin.GET("/announcements/count", h.Announcement.Count)
	admin.POST("/announcements", h.Announcement.Create)
	admin.PUT("/announcements/:id", h.Announcement.Update)
	admin.DELETE("/announcements/:id", h.Announcement.Delete)

	admin.PUT("/site-content", h.SiteContent.Update)

	// Superadmin-only endpoints.
	superadmin := authed.Group("/", middleware.RequireRole(domain.RoleSuperadmin))
	superadmin.POST("/members/:id", h.Member.UpdateRole)
	superadmin.PUT("/members/:id/number", h.Member.SetNumber)

	return r
}
