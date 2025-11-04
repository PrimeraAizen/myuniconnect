package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/PrimeraAizen/myuniconnect/internal/domain"
)

// Register handles user registration
func (h *Handler) Register(c *gin.Context) {
	var req domain.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	resp, err := h.services.AuthService.Register(c.Request.Context(), &req)
	if err != nil {
		if err == domain.ErrAlreadyExists {
			c.JSON(http.StatusConflict, ErrorResponse{
				Error: "user with this email already exists",
			})
			return
		}

		h.logger.WithComponent("auth").WithError(err).Error("Failed to register user")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "failed to register user",
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Login handles user login
func (h *Handler) Login(c *gin.Context) {
	var req domain.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	resp, err := h.services.AuthService.Login(c.Request.Context(), &req)
	if err != nil {
		if err == domain.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error: "invalid email or password",
			})
			return
		}

		if err == domain.ErrUserInactive {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error: "user account is inactive",
			})
			return
		}

		h.logger.WithComponent("auth").WithError(err).Error("Failed to login user")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "failed to login",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// RefreshToken handles token refresh
func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	if req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "refresh token is required",
		})
		return
	}

	resp, err := h.services.AuthService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if err == domain.ErrInvalidToken {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error: "invalid or expired refresh token",
			})
			return
		}

		if err == domain.ErrUserInactive {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error: "user account is inactive",
			})
			return
		}

		h.logger.WithComponent("auth").WithError(err).Error("Failed to refresh token")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "failed to refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// InitAuthRoutes initializes auth routes
func (h *Handler) InitAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.RefreshToken)
	}
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}
