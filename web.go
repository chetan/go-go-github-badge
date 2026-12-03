package go_go_github_badge

import (
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

const cacheBadgeSec = 3600
const contributionDays = 30

var allowedUsers = map[string]bool{}

//go:embed templates/badge.gohtml
var badgeTemplate string

//go:embed static/css/badge.css
var css string

func SetAllowedUsers(allowed []string) {
	for _, u := range allowed {
		allowedUsers[strings.TrimSpace(u)] = true
	}
}

func Run() {
	CreateClient()

	r := gin.Default()

	r.Static("/css", "./static/css")
	r.Static("/image", "./static/image")
	r.StaticFile("/crossdomain.xml", "./static/crossdomain.xml")
	r.SetHTMLTemplate(template.Must(template.New("badge.gohtml").Parse(badgeTemplate)))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.GET("/badge/:username", generateBadge)

	// port 8080
	r.Run()
}

func isUserAllowed(username string) bool {
	if len(allowedUsers) == 0 {
		return true
	}
	return allowedUsers[username]
}

func generateBadge(c *gin.Context) {
	username := c.Param("username")

	if !isUserAllowed(username) {
		c.String(http.StatusForbidden, "username not allowed")
		return
	}

	data := gin.H{"CSS": template.CSS(css), "username": username}
	if os.Getenv("GITHUB_TOKEN") != "" {
		profile, err := getProfile(username)
		if err != nil {
			log.Printf("GitHub badge profile: %v", err)
		} else {
			data["Profile"] = profile
		}
	}

	activity := loadActivity(c.Request.Context(), username)
	data["Activity"] = activity
	cacheSeconds := cacheBadgeSec
	if data["Profile"] == nil || activity.CalendarUnavailable || activity.StarsUnavailable {
		cacheSeconds = 60
	}
	c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", cacheSeconds))
	c.HTML(http.StatusOK, "badge.gohtml", data)
}

func getProfile(username string) (gin.H, error) {
	user, err := GetUser(username)
	if err != nil {
		return nil, err
	}
	contributions, err := GetLatestContributions(user, contributionDays)
	if err != nil {
		return nil, err
	}

	forkCount, err := GetForkCount(username)
	if err != nil {
		return nil, err
	}

	repoStats, err := GetRepoStats(username)
	if err != nil {
		return nil, err
	}

	langs := []string{}
	for _, r := range repoStats.Languages {
		if r.Name != "" {
			langs = append(langs, r.Name)
		}
	}

	return gin.H{
		"User":               user,
		"Followers":          contributions.User.Followers.TotalCount,
		"TotalContributions": contributions.User.ContributionsCollection.ContributionCalendar.TotalContributions,
		"Days":               contributionDays,
		"TotalRepos":         contributions.User.Repositories.TotalCount,
		"Repos":              contributions.User.Repositories.TotalCount - forkCount,
		"Forks":              forkCount,
		"Stargazers":         repoStats.StargazerCount,
		"AllLanguages":       strings.Join(langs, ", "),
	}, nil
}
