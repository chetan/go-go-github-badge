package go_go_github_badge

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"os"
	"strings"
	"time"
)

const contributionDays = 30

//go:embed templates/badge.gohtml
var badgeTemplate string

//go:embed static/css/badge.css
var css string

var badgeHTML = template.Must(template.New("badge.gohtml").Funcs(template.FuncMap{
	"join": strings.Join,
}).Parse(badgeTemplate))

type badgeData struct {
	Username    string        `json:"username"`
	ProfileURL  string        `json:"profile_url"`
	GeneratedAt time.Time     `json:"generated_at"`
	Profile     *badgeProfile `json:"profile"`
	Activity    badgeActivity `json:"activity"`
}

type badgeProfile struct {
	Login              string   `json:"login"`
	Name               string   `json:"name"`
	AvatarURL          string   `json:"avatar_url"`
	Followers          int      `json:"followers"`
	TotalContributions int      `json:"contributions"`
	Days               int      `json:"contribution_days"`
	Repos              int      `json:"repositories"`
	Forks              int      `json:"forks"`
	Stargazers         int      `json:"stargazers"`
	Languages          []string `json:"languages"`
}

func loadBadge(username string) badgeData {
	activity := make(chan badgeActivity, 1)
	go func() {
		activity <- loadActivity(context.Background(), username)
	}()

	var profile *badgeProfile
	if os.Getenv("GITHUB_TOKEN") != "" {
		var err error
		profile, err = getProfile(username)
		if err != nil {
			log.Printf("GitHub badge profile: %v", err)
		}
	}

	data := badgeData{
		Username:   username,
		ProfileURL: "https://github.com/" + username,
		Profile:    profile,
		Activity:   <-activity,
	}
	data.GeneratedAt = time.Now().UTC()
	return data
}

func getProfile(username string) (*badgeProfile, error) {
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

	langs := make([]string, 0, len(repoStats.Languages))
	for _, lang := range repoStats.Languages {
		if lang.Name != "" {
			langs = append(langs, lang.Name)
		}
	}

	return &badgeProfile{
		Login:              user.GetLogin(),
		Name:               user.GetName(),
		AvatarURL:          user.GetAvatarURL(),
		Followers:          contributions.User.Followers.TotalCount,
		TotalContributions: contributions.User.ContributionsCollection.ContributionCalendar.TotalContributions,
		Days:               contributionDays,
		Repos:              contributions.User.Repositories.TotalCount - forkCount,
		Forks:              forkCount,
		Stargazers:         repoStats.StargazerCount,
		Languages:          langs,
	}, nil
}

func renderBadge(data badgeData) ([]byte, error) {
	var body bytes.Buffer
	err := badgeHTML.Execute(&body, struct {
		CSS template.CSS
		badgeData
	}{template.CSS(css), data})
	return body.Bytes(), err
}

func Generate(username string) (string, error) {
	if !isUserAllowed(username) {
		return "", fmt.Errorf("username not allowed")
	}
	body, err := renderBadge(cachedBadge(username).data)
	return string(body), err
}
