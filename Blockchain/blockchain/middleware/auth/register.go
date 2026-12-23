package middleware

import (
	"net/http"

	"blockchain/chain"
	"blockchain/dto"

	"github.com/gin-gonic/gin"
)

func Register(bc *chain.Blockchain) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user dto.UserRegister
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
			return
		}

		block, err := bc.AddJSON(user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create block"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"user":  user,
			"block": block,
		})
	}
}
