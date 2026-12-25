package lyricvideo

// FFmpeg is lookFFmpeg for other packages: the ffmpeg the app found, or
// ErrNoFFmpeg.
func FFmpeg() (string, error) { return lookFFmpeg() }
