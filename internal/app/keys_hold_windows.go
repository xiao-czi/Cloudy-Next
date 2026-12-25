package app

// arrowKeyState reports whether → is held down now, and that it could tell.
func arrowKeyState() (down, known bool) {
	const vkRight = 0x27 // VK_RIGHT
	r, _, _ := procGetAsyncKeyState.Call(vkRight)
	return r&0x8000 != 0, true
}