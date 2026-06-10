package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetEthPrice(c *gin.Context) {
	log.Printf("prix ETH demandé depuis %s", c.ClientIP())
	
	// Trier le prix en temps réel au lieu de retourner une URL
	price, err := fetchPriceFromCoinGecko("ethereum")
	if err != nil {
		log.Printf("❌ Erreur récupération prix ETH: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch price"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"eth_price": price})
}

func (h *Handler) GetSolPrice(c *gin.Context) {
	log.Printf("prix SOL demandé depuis %s", c.ClientIP())
	
	// Trier le prix en temps réel au lieu de retourner une URL
	price, err := fetchPriceFromCoinGecko("solana")
	if err != nil {
		log.Printf("❌ Erreur récupération prix SOL: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch price"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"sol_price": price})
}

// fetchPriceFromCoinGecko récupère le prix d'une crypto depuis CoinGecko
func fetchPriceFromCoinGecko(coinId string) (float64, error) {
	url := "https://api.coingecko.com/api/v3/simple/price?ids=" + coinId + "&vs_currencies=usd"
	
	// Créer un client HTTP avec timeout
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	
	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return 0, err
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	
	// Parse JSON response: {"ethereum": {"usd": 2500.50}}
	var data map[string]map[string]float64
	if err := json.Unmarshal(body, &data); err != nil {
		return 0, err
	}
	
	if prices, ok := data[coinId]; ok {
		if price, ok := prices["usd"]; ok {
			return price, nil
		}
	}
	
	return 0, err
}
