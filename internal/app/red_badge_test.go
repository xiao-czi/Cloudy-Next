package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/netease"
)

func TestRedBadgeFormats(t *testing.T) {
	cases := []struct {
		n    int
		desc string
		want string
	}{
		{6666666, "100w+", "600w+"},
		{8178537, "100w+", "800w+"},
		{6822849, "100w+", "600w+"},
		{19052700, "1000w+", "1900w+"},
		{1000000, "100w+", "100w+"},
		{270000, "27w+", "20w+"},
		{230000, "23w+", "20w+"},
		{23000, "2w+", "2w+"},
		{10000, "1w+", "1w+"},
		{1234, "999+", "1k+"},
		{99, "99", "99"},
	}
	for _, c := range cases {
		if got := redBadge(c.n, c.desc); got != c.want {
			t.Errorf("redBadge(%d, %q) = %q, want %q", c.n, c.desc, got, c.want)
		}
	}
}

func TestCommentBadgeFormats(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{999, "999"},
		{1000, "1k+"},
		{9999, "9k+"},
		{23000, "2w+"},
		{249536, "20w+"},
		{19052700, "1900w+"},
		{6666666, "600w+"},
		{6822849, "600w+"},
	}
	for _, c := range cases {
		if got := commentBadge(c.n); got != c.want {
			t.Errorf("commentBadge(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestLikeBadgeAndTooltip(t *testing.T) {
	a := playerBarLayoutApp()
	a.redCounts = map[int64]*redCountState{
		7: {known: true, value: netease.RedCount{Count: 6822849, Description: "100w+"}},
	}
	tt := playerBarTester(a, 1280)
	r := barElement(t, tt, "喜欢")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !tt.HasText("6822849 人喜欢") {
		t.Fatalf("hovering like button did not show full count: %q", tt.Texts())
	}
}
