package go_go_github_badge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func Test_isUserAllowed(t *testing.T) {
	original := allowedUsers
	allowedUsers = make(map[string]bool)
	t.Cleanup(func() { allowedUsers = original })
	SetAllowedUsers([]string{"chetan", "foobar"})
	type args struct {
		username string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{"chetan", args{"chetan"}, true},
		{"foobar", args{"foobar"}, true},
		{"baz", args{"baz"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUserAllowed(tt.args.username); got != tt.want {
				t.Errorf("isUserAllowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isUserAllowedEmpty(t *testing.T) {
	SetAllowedUsers([]string{})
	type args struct {
		username string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{"chetan", args{"chetan"}, true},
		{"foobar", args{"foobar"}, true},
		{"baz", args{"baz"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUserAllowed(tt.args.username); got != tt.want {
				t.Errorf("isUserAllowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBadgeHTTPRejectsUnlistedUsers(t *testing.T) {
	original := allowedUsers
	t.Cleanup(func() { allowedUsers = original })

	router := gin.New()
	serve := serveBadge(func(*gin.Context, badgeData) {
		t.Fatal("unexpected badge render")
	})
	router.GET("/badge/:username", serve)
	router.GET("/badge/:username/data.json", serve)

	for _, test := range []struct {
		allowed []string
		path    string
	}{
		{nil, "/badge/chetan"},
		{[]string{" "}, "/badge/chetan/data.json"},
		{[]string{"chetan"}, "/badge/octocat"},
		{[]string{"chetan"}, "/badge/octocat/data.json"},
	} {
		SetAllowedUsers(test.allowed)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
		if recorder.Code != http.StatusForbidden {
			t.Errorf("%s: got status %d, want 403", test.path, recorder.Code)
		}
	}
}
