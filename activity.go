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
	calendarWeeks      = 12
	starDescriptionMax = 80
)

type calendarDay struct {
	Date              string `json:"date"`
	Weekday           int    `json:"weekday"`
	ContributionCount int    `json:"count"`
	ContributionLevel string `json:"level"`
}

type calendarWeek [7]*calendarDay

type starLink struct {
	Owner       string     `json:"owner"`
	Name        string     `json:"name"`
	FullName    string     `json:"full_name"`
	URL         string     `json:"url"`
	Description string     `json:"description"`
	StarCount   int        `json:"star_count"`
	StarredAt   *time.Time `json:"starred_at"`
}

func (star starLink) ShortDescription() string {
	description := []rune(strings.TrimSpace(star.Description))
	if len(description) > starDescriptionMax {
		return strings.TrimSpace(string(description[:starDescriptionMax-1])) + "…"
	}
	return string(description)
}

type badgeActivity struct {
	Weeks               []calendarWeek `json:"contribution_weeks"`
	Stars               []starLink     `json:"recent_stars"`
	CalendarUnavailable bool           `json:"calendar_unavailable"`
	StarsUnavailable    bool           `json:"stars_unavailable"`
}

func (activity badgeActivity) RecentCalendarDays() []*calendarDay {
	const mobileDays = 60
	days := make([]*calendarDay, 0, len(activity.Weeks)*7)
	for _, week := range activity.Weeks {
		for _, day := range week {
			if day != nil {
				days = append(days, day)
			}
		}
	}
	if len(days) > mobileDays {
		days = days[len(days)-mobileDays:]
	}
	return days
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
	weeks := make([]calendarWeek, 0, len(query.User.ContributionsCollection.ContributionCalendar.Weeks))
	for _, week := range query.User.ContributionsCollection.ContributionCalendar.Weeks {
		var row calendarWeek
		for i := range week.ContributionDays {
			day := &week.ContributionDays[i]
			if day.Weekday < 0 || day.Weekday >= len(row) {
				return nil, errors.New("GitHub returned an invalid calendar weekday")
			}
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
		var starredAt *time.Time
		if star.StarredAt != nil {
			starredAt = &star.StarredAt.Time
		}
		links = append(links, starLink{
			Owner:       repo.GetOwner().GetLogin(),
			Name:        repo.GetName(),
			FullName:    repo.GetFullName(),
			URL:         repo.GetHTMLURL(),
			Description: repo.GetDescription(),
			StarCount:   repo.GetStargazersCount(),
			StarredAt:   starredAt,
		})
	}
	return links, nil
}
