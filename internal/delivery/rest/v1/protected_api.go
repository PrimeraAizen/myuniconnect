package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/PrimeraAizen/myuniconnect/internal/delivery/middleware"
)

// InitProtectedRoutes initializes routes that require authentication
func (h *Handler) InitProtectedRoutes(api *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	protected := api.Group("/protected")
	protected.Use(authMiddleware)
	{
		protected.GET("/profile", h.GetProfile)
		protected.GET("/example", h.ProtectedExample)
	}
}

// GetProfile returns the current user's profile
// @Summary Get user profile
// @Description Get the authenticated user's profile
// @Tags user
// @Security BearerAuth
// @Produce json
// @Success 200 {object} ProfileResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /protected/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "unauthorized",
		})
		return
	}

	email, err := middleware.GetUserEmail(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "unauthorized",
		})
		return
	}

	c.JSON(http.StatusOK, ProfileResponse{
		UserID: userID,
		Email:  email,
	})
}

// ProtectedExample is an example of a protected endpoint
// @Summary Protected endpoint example
// @Description Example of an endpoint that requires authentication
// @Tags example
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Router /protected/example [get]
func (h *Handler) ProtectedExample(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	email, _ := middleware.GetUserEmail(c)

	c.JSON(http.StatusOK, gin.H{
		"message": "This is a protected endpoint",
		"user_id": userID,
		"email":   email,
	})
}

// ProfileResponse represents user profile response
type ProfileResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}
