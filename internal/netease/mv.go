package netease

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
)

// MVDetail is what NetEase knows of a song's music video
// (/api/mv/detail): its name, artists, cover and, above all, Brs — the
// chapter of the video each resolution is served from, a signed mp4
// address that expires after a few hours, so it is fetched afresh before
// each watch or download rather than kept.
type MVDetail struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	ArtistName  string            `json:"artistName"`
	Artists     []Artist          `json:"artists"`
	Cover       string            `json:"cover"`
	Desc        string            `json:"desc"`
	PublishTime string            `json:"publishTime"`
	PlayCount   int64             `json:"playCount"`
	Duration    int64             `json:"duration"` // milliseconds
	Brs         map[string]string `json:"brs"`
}

// MVDetailOf fetches the music video's detail, with the addresses of its
// resolutions, by its mv id (a track's MVid).
func MVDetailOf(id int64) (*MVDetail, error) {
	var res struct {
		Code int      `json:"code"`
		Data MVDetail `json:"data"`
	}
	q := url.Values{"id": {strconv.FormatInt(id, 10)}}
	if err := get("/api/mv/detail", q, &res); err != nil {
		return nil, err
	}
	if res.Code != 200 || res.Data.ID == 0 {
		return nil, fmt.Errorf("netease: mv %d detail: code %d", id, res.Code)
	}
	return &res.Data, nil
}

// Qualities lists the resolutions the video is available in, highest
// first: 1080, 720, 480, 240 and any others NetEase serves, as pixels of
// the shorter side.
func (d *MVDetail) Qualities() []int {
	out := make([]int, 0, len(d.Brs))
	for k, u := range d.Brs {
		if u == "" {
			continue
		}
		if r, err := strconv.Atoi(k); err == nil && r > 0 {
			out = append(out, r)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// URLFor is the address of the video at resolution r, or "" if NetEase
// does not serve it.
func (d *MVDetail) URLFor(r int) string {
	if d == nil {
		return ""
	}
	return d.Brs[strconv.Itoa(r)]
}

// MVid is the track's music video id, 0 if it has none: the song lists
// call it mvid, a song's detail mv.
func (t *Track) MVid() int64 {
	if t == nil {
		return 0
	}
	if t.MV > 0 {
		return t.MV
	}
	if t.MVID > 0 {
		return t.MVID
	}
	return 0
}

// MVQualityLabel names a resolution as the menus and the player show it.
func MVQualityLabel(r int) string {
	switch r {
	case 1080:
		return "1080P"
	case 720:
		return "720P"
	case 480:
		return "480P"
	case 240:
		return "240P"
	}
	return strconv.Itoa(r) + "P"
}
