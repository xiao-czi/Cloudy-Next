package app

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui/shader"
)

// A scene's shaders are compiled the first time they are drawn. On a big
// scene that takes long enough to freeze the frame, and the settings page
// draws a preview of the chosen scene as soon as it opens. Compile them on
// goroutines ahead of that and show the embedded still until they are ready,
// so opening the page and switching scenes stays smooth.
type sceneWarm struct {
	mu     sync.Mutex
	ready  map[string]bool // scenes whose shaders can be drawn
	queued map[string]bool // those ready, being compiled, or waiting their turn
	sem    chan struct{}   // limits how many scenes compile at once
}

// shaders returns the shaders a scene paints with: its main shader, what
// paints over it, and the stars.
func (sc backdropScene) shaders() []func() *shader.Shader {
	if sc.shader == nil {
		return []func() *shader.Shader{fogShader}
	}
	out := []func() *shader.Shader{sc.shader}
	if sc.over != nil {
		out = append(out, sc.over)
	}
	if sc.stars > 0 {
		out = append(out, starsOverShader)
	}
	return out
}

// sceneWarmSettle is how long a scene waits after its shaders compiled before
// the live preview uses them. The older renderer starts Direct3D's compiler
// on its own goroutine when a shader compiles and has no way to wait for it;
// this gives the common case (the disk cache) time to load so the first
// preview frame does not stall.
const sceneWarmSettle = 600 * time.Millisecond

// sceneWorkers is how many scenes warm at once: compiling all of them on
// every core left none for the window.
const sceneWorkers = 2

// warmScenes compiles all the scenes' shaders in the background, the scene
// showing first, once the settings are opened.
func (a *app) warmScenes() {
	if a.win == nil {
		return
	}
	first := backdropSceneOf(a.settings.FogStyle).id
	a.warmScene(first)
	for _, sc := range backdropScenes {
		a.warmScene(sc.id)
	}
}

// sceneReadyFirst reports whether id's scene can be drawn on the GPU now,
// starting to compile it if it is not. Once compiled the app redraws, so a
// preview that showed the embedded still switches to the live scene.
func (a *app) sceneReadyFirst(id string) bool {
	id = backdropSceneOf(id).id
	if a.win == nil {
		return true
	}
	w := &a.scenes
	w.mu.Lock()
	ready := w.ready[id]
	w.mu.Unlock()
	if ready {
		return true
	}
	a.warmScene(id)
	return false
}

// warmScene compiles one scene's shaders in the background once.
func (a *app) warmScene(id string) {
	id = backdropSceneOf(id).id
	w := &a.scenes
	w.mu.Lock()
	if w.ready == nil {
		w.ready = map[string]bool{}
		w.queued = map[string]bool{}
		w.sem = make(chan struct{}, sceneWorkers)
	}
	if w.queued[id] || w.ready[id] {
		w.mu.Unlock()
		return
	}
	w.queued[id] = true
	sem := w.sem
	w.mu.Unlock()
	go func() {
		sem <- struct{}{}
		if sc := backdropSceneOf(id); sc != nil {
			for _, sh := range sc.shaders() {
				sh()
			}
		}
		<-sem
		// Give the graphics backend's own compiler time to load its cached
		// code before the live scene is drawn.
		time.Sleep(sceneWarmSettle)
		w.mu.Lock()
		w.ready[id] = true
		w.mu.Unlock()
		a.post(func() {})
	}()
}
