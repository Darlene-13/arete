package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/Darlene-13/arete/internal/models"
)

const ctxOwner = "owner"

func LoadOwner(owners *models.OwnerModel, onError func(*gin.Context, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		owner, err := owners.Current(c.Request.Context())
		if err != nil {
			c.Abort()
			onError(c, err)
			return
		}
		c.Set(ctxOwner, owner)
	}
}

func Owner(c *gin.Context) models.Owner { return c.MustGet(ctxOwner).(models.Owner) }
