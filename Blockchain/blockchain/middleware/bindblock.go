package middleware

import (
	"net/http"

	"blockchain/chain"

	"github.com/gin-gonic/gin"
)

func BindAndAddBlock[T any](bc *chain.Blockchain) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input T
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
			return
		}

		block, err := bc.AddJSON(input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create block"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"block": block,
		})
	}
}
