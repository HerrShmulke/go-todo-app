package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"todo-app/internal/ratelimit"

	"github.com/gin-gonic/gin"
)

const refreshCookiePath = "/api/v1/auth"

type Handler struct {
	service *Service
	limiter *ratelimit.Limiter
}

func NewHandler(service *Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{
		service: service,
		limiter: limiter,
	}
}

func (h *Handler) Register(c *gin.Context) {
	var req AuthRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.service.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ToRegisterResponse(user))
}

func (h *Handler) Login(c *gin.Context) {
	var req AuthRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	identity := c.ClientIP() + ":" + strings.ToLower(strings.TrimSpace(req.Email))

	allowed, retryAfter, err := h.limiter.Allow(
		c.Request.Context(),
		"login:identity",
		identity,
		5,
		15*time.Minute,
	)

	if err != nil {
		slog.Error("login rate limit check failed", "error", err)

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "service temporarily unavailable",
		})
		return
	}

	if !allowed {
		ratelimit.WriteRateLimitResponse(c, retryAfter)
		return
	}

	tokenPair, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.handleError(c, err)
		return
	}

	h.setRefreshCookie(c, tokenPair.RefreshToken)

	c.JSON(http.StatusOK, gin.H{"accessToken": tokenPair.AccessToken})
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	tokens, err := h.service.Refresh(c.Request.Context(), refreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	h.setRefreshCookie(c, tokens.RefreshToken)

	c.JSON(http.StatusOK, gin.H{"accessToken": tokens.AccessToken})
}

func (h *Handler) Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err == nil && refreshToken != "" {
		if err := h.service.Logout(c.Request.Context(), refreshToken); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to logout",
			})
			return
		}
	}

	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie(
		"refresh_token",
		"",
		-1,
		refreshCookiePath,
		"",
		true,
		true,
	)

	c.Status(http.StatusNoContent)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidPassword):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, ErrInvalidEmail):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, ErrUserAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})

	default:
		slog.Error("handler error", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}
}

func (h *Handler) setRefreshCookie(c *gin.Context, t string) {
	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie(
		"refresh_token",
		t,
		int(refreshTokenTTL.Seconds()),
		refreshCookiePath,
		"",
		true,
		true,
	)
}
