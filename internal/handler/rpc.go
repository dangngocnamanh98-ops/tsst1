package handler

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *Handler) RPCProxy(c *gin.Context) {
	chainID := c.Param("chainId")

	var providerURL string
	for _, ch := range h.cfg.EVMChains {
		if ch.ID == chainID {
			providerURL = ch.Provider
			break
		}
	}

	if providerURL == "" {
		log.Printf("❌ Chain %s not found in config\n", chainID)
		c.JSON(http.StatusNotFound, gin.H{"error": "chaîne non supportée"})
		return
	}

	log.Printf("📡 RPC Proxy: Chain %s → %s\n", chainID, providerURL)

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "corps de requête invalide"})
		return
	}

	// Créer un client HTTP avec timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Post(providerURL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("❌ RPC Error for chain %s: %v\n", chainID, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "provider injoignable"})
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erreur lecture réponse"})
		return
	}

	log.Printf("✅ RPC Response for chain %s: Status %d\n", chainID, resp.StatusCode)
	c.Data(resp.StatusCode, "application/json", respBody)
}

func (h *Handler) SolanaRPCProxy(c *gin.Context) {
	if len(h.cfg.SolChains) == 0 || h.cfg.SolChains[0].SolProvider == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Solana provider non configuré"})
		return
	}

	providerURL := h.cfg.SolChains[0].SolProvider

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "corps de requête invalide"})
		return
	}

	// Créer un client HTTP avec timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Post(providerURL, "application/json", bytes.NewReader(body))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "provider Solana injoignable"})
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erreur lecture réponse Solana"})
		return
	}

	c.Data(resp.StatusCode, "application/json", respBody)
}
