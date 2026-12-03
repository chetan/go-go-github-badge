package go_go_github_badge

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v39/github"
	"github.com/shurcooL/githubv4"
)

const (
	calendarWeeks      = 4
	starDescriptionMax = 80
)

type calendarDay struct {
	Date              string
	Weekday           int
	ContributionCount int
	ContributionLevel string
}

type calendarWeek [7]*calendarDay

type starLink struct {
	Owner       string
	Name        string
	FullName    string
	URL         string
	Description string
	StarCount   int
}

type badgeActivity struct {
	Weeks               []calendarWeek
	Stars               []starLink
	CalendarUnavailable bool
	StarsUnavailable    bool
}

func loadActivity(ctx context.Context, username string) badgeActivity {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	stars := make(chan []starLink, 1)
	go func() {
		links, err := recentStars(ctx, username)
		if err != nil {
			log.Printf("GitHub badge stars: %v", err)
		}
		stars <- links
	}()

	weeks, err := recentContributions(ctx, username)
	if err != nil {
		log.Printf("GitHub badge calendar: %v", err)
	}
	links := <-stars
	return badgeActivity{
		Weeks:               weeks,
		Stars:               links,
		CalendarUnavailable: err != nil,
		StarsUnavailable:    links == nil,
	}
}

func recentContributions(ctx context.Context, username string) ([]calendarWeek, error) {
	if os.Getenv("GITHUB_TOKEN") == "" {
		return nil, errors.New("GITHUB_TOKEN is missing")
	}
	var query struct {
		User struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					Weeks []struct {
						ContributionDays []calendarDay
					}
				}
			} `graphql:"contributionsCollection(from: $from, to: $to)"`
		} `graphql:"user(login: $login)"`
	}
	today := time.Now().UTC()
	sunday := today.Truncate(24*time.Hour).AddDate(0, 0, -int(today.Weekday()))
	variables := map[string]interface{}{
		"login": githubv4.String(username),
		"from":  githubv4.DateTime{Time: sunday.AddDate(0, 0, -7*(calendarWeeks-1))},
		"to":    githubv4.DateTime{Time: today},
	}
	if err := gclient.Query(ctx, &query, variables); err != nil {
		return nil, err
	}
	var weeks []calendarWeek
	for _, week := range query.User.ContributionsCollection.ContributionCalendar.Weeks {
		var row calendarWeek
		for i := range week.ContributionDays {
			day := &week.ContributionDays[i]
			row[day.Weekday] = day
		}
		weeks = append(weeks, row)
	}
	return weeks, nil
}

func recentStars(ctx context.Context, username string) ([]starLink, error) {
	// The REST client is unauthenticated, so only public stars are shown.
	stars, _, err := client.Activity.ListStarred(ctx, username, &github.ActivityListStarredOptions{
		Sort: "created", Direction: "desc", ListOptions: github.ListOptions{PerPage: 3},
	})
	if err != nil {
		return nil, err
	}
	links := make([]starLink, 0, len(stars))
	for _, star := range stars {
		repo := star.Repository
		description := []rune(strings.TrimSpace(repo.GetDescription()))
		summary := string(description)
		if len(description) > starDescriptionMax {
			summary = strings.TrimSpace(string(description[:starDescriptionMax-1])) + "…"
		}
		links = append(links, starLink{
			Owner:       repo.GetOwner().GetLogin(),
			Name:        repo.GetName(),
			FullName:    repo.GetFullName(),
			URL:         repo.GetHTMLURL(),
			Description: summary,
			StarCount:   repo.GetStargazersCount(),
		})
	}
	return links, nil
}
