package netease

import (
	"encoding/json"
	"testing"
)

func TestMVDetailQualities(t *testing.T) {
	var d MVDetail
	raw := `{"id":10934105,"name":"Stuck with U","artistName":"Ariana Grande / Justin Bieber",
		"duration":257000,"brs":{"240":"http://a/240.mp4","1080":"http://a/1080.mp4","720":"http://a/720.mp4","480":"http://a/480.mp4","128":"http://a/128.mp4"}}`
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}
	got := d.Qualities()
	want := []int{1080, 720, 480, 240, 128}
	if len(got) != len(want) {
		t.Fatalf("Qualities = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Qualities = %v, want %v", got, want)
		}
	}
	if d.URLFor(720) != "http://a/720.mp4" || d.URLFor(2160) != "" {
		t.Fatalf("URLFor wrong: %q %q", d.URLFor(720), d.URLFor(2160))
	}
	if MVQualityLabel(1080) != "1080P" || MVQualityLabel(144) != "144P" {
		t.Fatalf("MVQualityLabel wrong: %q %q", MVQualityLabel(1080), MVQualityLabel(144))
	}
}

func TestTrackMVid(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int64
	}{
		{`{"id":1,"mvid":10934105}`, 10934105},
		{`{"id":1,"mv":10934105}`, 10934105},
		{`{"id":1,"mv":0,"mvid":7}`, 7},
		{`{"id":1}`, 0},
	} {
		var tr Track
		if err := json.Unmarshal([]byte(tc.raw), &tr); err != nil {
			t.Fatal(err)
		}
		if got := tr.MVid(); got != tc.want {
			t.Errorf("%s: MVid = %d, want %d", tc.raw, got, tc.want)
		}
	}
}
