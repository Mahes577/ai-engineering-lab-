package httpapi

import (
	"log/slog"
	"strings"
	"time"

	"github.com/Mahes577/ai-engineering-lab-/backend/internal/auth"
	"github.com/Mahes577/ai-engineering-lab-/backend/internal/config"
	"github.com/Mahes577/ai-engineering-lab-/backend/internal/organization"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const userIDKey = "authenticated_user_id"

func NewRouter(cfg config.Config, db *pgxpool.Pool, log *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), securityHeaders(), requestLogger(log))
	a := auth.NewServiceWithKeys(auth.NewRepository(db), cfg.JWTActiveKeyID, cfg.JWTVerificationKeys, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	var emailSender auth.VerificationEmailSender
	if cfg.SMTPHost != "" {
		emailSender = auth.NewSMTPEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom, cfg.AppBaseURL)
	}
	o := organization.NewService(organization.NewRepository(db))
	api := r.Group("/api/v1")
	api.Use(requestBodyLimit())
	// Keep production limits strict while allowing deterministic multi-account
	// browser/API suites to exercise full auth lifecycles in the test environment.
	authLimit := func(productionLimit int) int {
		if cfg.Environment == "test" { return 100 }
		return productionLimit
	}
	api.POST("/auth/register", newIPRateLimiter(authLimit(5), time.Minute, cfg.TrustedProxyCIDRs).middleware(), registerHandler(a, emailSender, cfg.AppBaseURL, cfg.Environment == "production"))
	api.POST("/auth/verify-email", newIPRateLimiter(authLimit(10), time.Minute, cfg.TrustedProxyCIDRs).middleware(), verifyEmailHandler(a))
	api.POST("/auth/resend-verification", newIPRateLimiter(authLimit(3), time.Minute, cfg.TrustedProxyCIDRs).middleware(), resendVerificationHandler(a, emailSender, cfg.AppBaseURL, cfg.Environment == "production"))
	api.POST("/auth/login", newIPRateLimiter(authLimit(5), time.Minute, cfg.TrustedProxyCIDRs).middleware(), loginHandler(a))
	api.POST("/auth/refresh", newIPRateLimiter(authLimit(30), time.Minute, cfg.TrustedProxyCIDRs).middleware(), refreshHandler(a))
	// Possession of the refresh token is sufficient to revoke that session.
	// Do not require an unexpired access token: otherwise logout fails precisely
	// when the access token expires and leaves the refresh session active.
	api.POST("/auth/logout", logoutHandler(a))
	p := api.Group("")
	p.Use(authMiddleware(a))
	p.GET("/users/me", meHandler(a))
	p.PATCH("/users/me", updateProfileHandler(a))
	p.POST("/organizations", createOrganizationHandler(o))
	p.GET("/organizations", listOrganizationsHandler(o))
	p.GET("/organizations/:orgID", requirePermission(o, organization.PermissionOrganizationView), getOrganizationHandler(o))
	p.PATCH("/organizations/:orgID", requirePermission(o, organization.PermissionOrganizationManage), updateOrganizationHandler(o))
	p.GET("/organizations/:orgID/members/me", currentMemberHandler(o))
	p.GET("/organizations/:orgID/members", requirePermission(o, organization.PermissionMembersView), listMembersHandler(o))
	p.PATCH("/organizations/:orgID/members/:userID/permissions", requirePermission(o, organization.PermissionMembersManage), setPermissionsHandler(o))
	p.DELETE("/organizations/:orgID/members/:userID", requirePermission(o, organization.PermissionMembersManage), removeMemberHandler(o))
	p.GET("/organizations/:orgID/invitations", requirePermission(o, organization.PermissionMembersManage), listInvitationsHandler(o))
	p.POST("/organizations/:orgID/invitations", requirePermission(o, organization.PermissionMembersInvite), createInvitationHandler(o))
	p.DELETE("/organizations/:orgID/invitations/:invitationID", requirePermission(o, organization.PermissionMembersManage), revokeInvitationHandler(o))
	p.POST("/organizations/invitations/accept", acceptInvitationHandler(o, a))
	return r
}

func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("http request", "method", c.Request.Method, "path", c.Request.URL.Path, "status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}

func authMiddleware(s *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(p) != 2 || !strings.EqualFold(p[0], "Bearer") {
			fail(c, 401, "unauthorized", "A valid bearer access token is required.")
			return
		}
		id, e := s.Authenticate(p[1])
		if e != nil {
			fail(c, 401, "unauthorized", "Access token is invalid or expired.")
			return
		}
		c.Set(userIDKey, id)
		c.Next()
	}
}

func currentUser(c *gin.Context) uuid.UUID {
	id, _ := c.Get(userIDKey)
	u, _ := id.(uuid.UUID)
	return u
}

func parseID(c *gin.Context, key string) (uuid.UUID, bool) {
	id, e := uuid.Parse(c.Param(key))
	if e != nil {
		fail(c, 400, "invalid_id", "The supplied identifier is invalid.")
		return uuid.Nil, false
	}
	return id, true
}

func requirePermission(s *organization.Service, p string) gin.HandlerFunc {
	return func(c *gin.Context) {
		org, ok := parseID(c, "orgID")
		if !ok {
			return
		}
		yes, e := s.HasPermission(c.Request.Context(), currentUser(c), org, p)
		if e != nil {
			fail(c, 500, "internal_error", "Unable to verify organization permissions.")
			return
		}
		if !yes {
			fail(c, 403, "forbidden", "You do not have the required organization permission.")
			return
		}
		c.Next()
	}
}
