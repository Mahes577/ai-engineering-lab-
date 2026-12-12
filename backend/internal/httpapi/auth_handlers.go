package httpapi

import (
    "errors"
    "net/url"
    "strings"

    "github.com/Mahes577/ai-engineering-lab-/backend/internal/auth"
    "github.com/gin-gonic/gin"
)

type registerRequest struct {
    Email string `json:"email" binding:"required,email,max=254"`
    DisplayName string `json:"display_name" binding:"required,min=2,max=100"`
    Password string `json:"password" binding:"required,min=10,max=72"`
}
type loginRequest struct { Email string `json:"email" binding:"required,email,max=254"`; Password string `json:"password" binding:"required,min=1,max=72"` }
type refreshRequest struct { RefreshToken string `json:"refresh_token" binding:"required"` }
type profileRequest struct { DisplayName string `json:"display_name" binding:"required,min=2,max=100"` }
type verifyEmailRequest struct { Token string `json:"token" binding:"required,min=32,max=128"` }
type resendVerificationRequest struct { Email string `json:"email" binding:"required,email,max=254"` }

func registerHandler(s *auth.Service, sender auth.VerificationEmailSender, appBaseURL string, production bool) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request registerRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        user, token, err := s.Register(c.Request.Context(), request.Email, request.DisplayName, request.Password)
        if err != nil {
            if errors.Is(err, auth.ErrConflict) { fail(c, 409, "email_exists", "An account with this email already exists."); return }
            if errors.Is(err, auth.ErrValidation) { badRequest(c); return }
            fail(c, 500, "internal_error", "Unable to create account."); return
        }
        if sender != nil {
            if err = sender.SendVerification(c.Request.Context(), user.Email, user.DisplayName, token); err != nil {
                fail(c, 503, "verification_delivery_failed", "Your account was created, but verification email delivery failed. Contact support before retrying."); return
            }
        } else if production {
            fail(c, 503, "verification_delivery_unavailable", "Email verification is temporarily unavailable."); return
        }
        response := gin.H{"user": user, "verification_required": true}
        if !production && sender == nil {
            response["verification_url"] = strings.TrimRight(appBaseURL, "/") + "/verify-email?token=" + url.QueryEscape(token)
        }
        respond(c, 201, response)
    }
}


func resendVerificationHandler(s *auth.Service, sender auth.VerificationEmailSender, appBaseURL string, production bool) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request resendVerificationRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        user, token, found, err := s.ResendVerification(c.Request.Context(), request.Email)
        if err != nil {
            if errors.Is(err, auth.ErrValidation) { badRequest(c); return }
            fail(c, 500, "internal_error", "Unable to process verification request."); return
        }
        response := gin.H{"message": "If this account needs verification, a new link has been sent."}
        if found {
            if sender != nil {
                if err = sender.SendVerification(c.Request.Context(), user.Email, user.DisplayName, token); err != nil {
                    fail(c, 503, "verification_delivery_failed", "Unable to deliver the verification email. Please try again later."); return
                }
            } else if production {
                fail(c, 503, "verification_delivery_unavailable", "Email verification is temporarily unavailable."); return
            } else {
                response["verification_url"] = strings.TrimRight(appBaseURL, "/") + "/verify-email?token=" + url.QueryEscape(token)
            }
        }
        respond(c, 202, response)
    }
}

func verifyEmailHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request verifyEmailRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        if err := s.VerifyEmail(c.Request.Context(), request.Token); err != nil {
            if errors.Is(err, auth.ErrInvalidVerificationToken) { fail(c, 400, "invalid_verification_token", "This verification link is invalid, expired, or already used."); return }
            fail(c, 500, "internal_error", "Unable to verify email address."); return
        }
        respond(c, 200, gin.H{"verified": true})
    }
}

func loginHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request loginRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        user, tokens, err := s.Login(c.Request.Context(), request.Email, request.Password)
        if err != nil {
            if errors.Is(err, auth.ErrInvalidCredentials) { fail(c, 401, "invalid_credentials", "Email or password is incorrect."); return }
            if errors.Is(err, auth.ErrEmailNotVerified) { fail(c, 403, "email_not_verified", "Verify your email address before signing in."); return }
            fail(c, 500, "internal_error", "Unable to log in."); return
        }
        respond(c, 200, gin.H{"user": user, "tokens": tokens})
    }
}

func refreshHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request refreshRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        tokens, err := s.Refresh(c.Request.Context(), request.RefreshToken)
        if err != nil {
            if errors.Is(err, auth.ErrInvalidToken) { fail(c, 401, "invalid_refresh_token", "Refresh token is invalid, expired, or already used."); return }
            fail(c, 500, "internal_error", "Unable to refresh session."); return
        }
        respond(c, 200, tokens)
    }
}

func logoutHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request refreshRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        if err := s.Logout(c.Request.Context(), request.RefreshToken); err != nil {
            if errors.Is(err, auth.ErrInvalidToken) { fail(c, 401, "invalid_refresh_token", "Refresh token is invalid."); return }
            fail(c, 500, "internal_error", "Unable to log out."); return
        }
        respond(c, 200, gin.H{"logged_out": true})
    }
}

func meHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        user, err := s.Me(c.Request.Context(), currentUser(c))
        if err != nil {
            if errors.Is(err, auth.ErrNotFound) { fail(c, 404, "not_found", "User profile was not found."); return }
            fail(c, 500, "internal_error", "Unable to load profile."); return
        }
        respond(c, 200, user)
    }
}

func updateProfileHandler(s *auth.Service) gin.HandlerFunc {
    return func(c *gin.Context) {
        var request profileRequest
        if c.ShouldBindJSON(&request) != nil { badRequest(c); return }
        user, err := s.UpdateProfile(c.Request.Context(), currentUser(c), strings.TrimSpace(request.DisplayName))
        if err != nil {
            if errors.Is(err, auth.ErrValidation) { badRequest(c); return }
            if errors.Is(err, auth.ErrNotFound) { fail(c, 404, "not_found", "User profile was not found."); return }
            fail(c, 500, "internal_error", "Unable to update profile."); return
        }
        respond(c, 200, user)
    }
}
