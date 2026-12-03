package go_go_github_badge

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var allowedUsers = map[string]bool{}

func SetAllowedUsers(allowed []string) {
	allowedUsers = make(map[string]bool, len(allowed))
	for _, u := range allowed {
		if username := strings.TrimSpace(u); username != "" {
			allowedUsers[username] = true
		}
	}
}

func Run() {
	CreateClient()
	if os.Getenv("BADGE_PREWARM") == "1" {
		for username := range allowedUsers {
			cachedBadge(username)
		}
	}

	r := gin.Default()

	r.Static("/css", "./static/css")
	r.Static("/image", "./static/image")
	r.StaticFile("/crossdomain.xml", "./static/crossdomain.xml")

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.GET("/badge/:username", serveBadge(writeBadgeHTML))
	r.GET("/badge/:username/data.json", serveBadge(writeBadgeJSON))

	// port 8080
	r.Run()
}

func isUserAllowed(username string) bool {
	if len(allowedUsers) == 0 {
		return true
	}
	return allowedUsers[username]
}

func serveBadge(write func(*gin.Context, badgeData)) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		if len(allowedUsers) == 0 || !isUserAllowed(username) {
			c.String(http.StatusForbidden, "username not allowed")
			return
		}
		snapshot := cachedBadge(username)
		// A late cache hit should not restart the snapshot's freshness window.
		seconds := time.Until(snapshot.expiresAt) / time.Second
		if seconds < 0 {
			seconds = 0
		}
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", seconds))
		write(c, snapshot.data)
	}
}

func writeBadgeHTML(c *gin.Context, data badgeData) {
	body, err := renderBadge(data)
	if err != nil {
		log.Printf("GitHub badge template: %v", err)
		c.Header("Cache-Control", "no-store")
		c.String(http.StatusInternalServerError, "badge temporarily unavailable")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", body)
}

func writeBadgeJSON(c *gin.Context, data badgeData) {
	c.Header("Access-Control-Allow-Origin", "*")
	c.JSON(http.StatusOK, data)
}
