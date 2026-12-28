package app

import "testing"

func TestTaskbarLyricsShapeLeavesEmptyTaskbar(t *testing.T) {
	// Left room: the window is as wide as the lyrics, the region covers the
	// cover, line and buttons and never reaches past the window.
	room := tbRect{L: 0, T: 0, R: 700, B: 48}
	got := tbShapeRects(260, true, room, 96, 120, false)
	if len(got) != 1 || got[0][0] != 0 {
		t.Fatalf("left shape = %v", got)
	}
	if got[0][1] <= 32+10+120 || got[0][1] > 260 {
		t.Fatalf("left shape right = %v, want around the content within 260", got[0][1])
	}

	// Right room: the window is tbMaxW wide and the lyrics sit at its right,
	// so when not hovered the empty left part and the hidden-button part at
	// the right end both stay outside the region: right-click there reaches
	// the taskbar. Hovering opens the whole body so the buttons can be used.
	bodyLeft := float32(tbMaxW - 260)
	got = tbShapeRects(260, false, room, 96, 20, false)
	if len(got) != 1 {
		t.Fatalf("short right shape = %v", got)
	}
	if got[0][0] != bodyLeft {
		t.Fatalf("short right shape starts at %v, want body left %v", got[0][0], bodyLeft)
	}
	if wantMax := bodyLeft + 48 + 20 + 4; got[0][1] > wantMax || got[0][1] < bodyLeft+48+20 {
		t.Fatalf("short right shape right = %v, want <= %v", got[0][1], wantMax)
	}
	if got[0][1] > tbMaxW-float32(tbPad)-float32(4*tbButton+3*tbButtonGap) {
		t.Fatalf("short right shape reaches the hidden buttons at %v", got[0][1])
	}

	got = tbShapeRects(260, false, room, 96, 120, true)
	if len(got) != 1 || got[0][0] != bodyLeft || got[0][1] != tbMaxW {
		t.Fatalf("hovered right shape = %v, want body %v..%v", got, bodyLeft, tbMaxW)
	}

	// A line wider than the room stays inside the window.
	got = tbShapeRects(260, true, room, 96, 2000, false)
	if got[0][1] > 260 {
		t.Fatalf("long line left shape right = %v > 260", got[0][1])
	}
}
