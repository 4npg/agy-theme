package picker

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/agy/agy-theme/internal/catalog"
)

type fakeTerminal struct {
	width  int
	height int
	keys   chan Key
	writes []string
	closed bool
	mu     sync.Mutex
}

func newFakeTerminal(keys ...Key) *fakeTerminal {
	ch := make(chan Key, len(keys)+8)
	for _, k := range keys {
		ch <- k
	}
	return &fakeTerminal{
		width:  100,
		height: 24,
		keys:   ch,
	}
}

func (f *fakeTerminal) Size() (int, int) { return f.width, f.height }

func (f *fakeTerminal) ReadKey() (Key, error) {
	k, ok := <-f.keys
	if !ok {
		return Key{Kind: KeyEsc}, nil
	}
	return k, nil
}

func (f *fakeTerminal) Write(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes = append(f.writes, s)
}

func (f *fakeTerminal) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func sampleThemes() []catalog.Theme {
	return []catalog.Theme{
		{ID: "aurora", Name: "Aurora", Light: false, Sky: "#070b14", FG: "#e6edf3", Accent: "#64d8cb", Panel: "#0d1522", Chrome: "#0a101b"},
		{ID: "jelly", Name: "Jellyfish", Light: false, Sky: "#080c18", FG: "#e6edf3", Accent: "#7c9cff", Panel: "#101628", Chrome: "#0b1020"},
		{ID: "boats", Name: "Paper Boats", Light: true, Sky: "#f4efe6", FG: "#24303c", Accent: "#3b82f6", Panel: "#faf6ef", Chrome: "#ece5d8"},
		{ID: "sakura", Name: "Sakura", Light: true, Sky: "#fff5f7", FG: "#3b232b", Accent: "#ec4899", Panel: "#fff9fa", Chrome: "#fce7f3"},
		{ID: "neon", Name: "Neon Alley", Light: false, Sky: "#0c0716", FG: "#f5e9ff", Accent: "#f43f5e", Panel: "#160d26", Chrome: "#110a1d"},
	}
}

func TestFilterThemesFuzzyAndPolarity(t *testing.T) {
	themes := sampleThemes()

	dark := FilterThemes(themes, "dark", "")
	if len(dark) != 3 {
		t.Fatalf("expected 3 dark themes, got %d", len(dark))
	}
	light := FilterThemes(themes, "light", "")
	if len(light) != 2 {
		t.Fatalf("expected 2 light themes, got %d", len(light))
	}

	// Substring match ranks Jellyfish first for "jel".
	jel := FilterThemes(themes, "all", "jel")
	if len(jel) != 1 || jel[0].ID != "jelly" {
		t.Fatalf("expected [jelly] for 'jel', got %+v", jel)
	}

	// Subsequence match on name: "pbt" matches "Paper Boats".
	subseq := FilterThemes(themes, "all", "pbt")
	if len(subseq) == 0 || subseq[0].ID != "boats" {
		t.Fatalf("expected subsequence 'pbt' to match boats, got %+v", subseq)
	}
}

func TestPickerInitialHighlightNoRedundantWriteAndQueryPrepopulate(t *testing.T) {
	themes := sampleThemes()

	t.Run("initial_enabled_highlights_current_without_preview_write", func(t *testing.T) {
		term := newFakeTerminal(Key{Kind: KeyEnter})
		previewCount := 0
		var committedID string

		sel, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "jelly",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  10 * time.Millisecond,
		}, Callbacks{
			ApplyPreview: func(th catalog.Theme, gif string) { previewCount++ },
			Commit:       func(th catalog.Theme) error { committedID = th.ID; return nil },
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !committed || sel == nil || sel.ID != "jelly" || committedID != "jelly" {
			t.Fatalf("expected commit jelly, got sel=%v committed=%v committedID=%q", sel, committed, committedID)
		}
		if previewCount != 0 {
			t.Fatalf("expected 0 preview writes on open when InitialEnabled and cursor stayed on InitialTheme, got %d", previewCount)
		}
	})

	t.Run("positional_query_prepopulates_and_previews", func(t *testing.T) {
		term := newFakeTerminal(Key{Kind: KeyEnter})
		var previewed []string
		var committedID string

		sel, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "aurora",
			InitialQuery:   "jel",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  10 * time.Millisecond,
		}, Callbacks{
			CachedGif: func(th catalog.Theme) (string, bool) { return "/cache/" + th.ID + ".gif", true },
			ApplyPreview: func(th catalog.Theme, gif string) {
				previewed = append(previewed, th.ID+":"+gif)
			},
			Commit: func(th catalog.Theme) error { committedID = th.ID; return nil },
		})
		if err != nil || !committed || sel == nil || sel.ID != "jelly" || committedID != "jelly" {
			t.Fatalf("expected pre-populated query 'jel' to commit jelly, got sel=%v committed=%v err=%v", sel, committed, err)
		}
		if len(previewed) != 1 || previewed[0] != "jelly:/cache/jelly.gif" {
			t.Fatalf("expected immediate cached preview for jelly, got %v", previewed)
		}
	})
}

func TestPickerNavigationTabBackspaceEscCtrlC(t *testing.T) {
	themes := sampleThemes()

	t.Run("navigate_tab_type_backspace_and_commit", func(t *testing.T) {
		// Start on aurora (index 0 in all).
		// Tab -> dark [aurora, jelly, neon], KeyDown -> jelly, KeyPageDown -> neon, KeyUp -> jelly,
		// Tab -> light [boats, sakura], type 's' -> [sakura], Backspace -> [boats, sakura], Enter -> boats.
		term := newFakeTerminal(
			Key{Kind: KeyTab},
			Key{Kind: KeyDown},
			Key{Kind: KeyPageDown},
			Key{Kind: KeyUp},
			Key{Kind: KeyTab},
			Key{Kind: KeyRune, Rune: 's'},
			Key{Kind: KeyBackspace},
			Key{Kind: KeyEnter},
		)
		var previews []string
		var committedID string

		sel, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "aurora",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  10 * time.Millisecond,
		}, Callbacks{
			CachedGif: func(th catalog.Theme) (string, bool) {
				if th.ID == "boats" {
					return "/cache/boats.gif", true
				}
				return "", false
			},
			ApplyPreview: func(th catalog.Theme, gif string) {
				previews = append(previews, th.ID+":"+gif)
			},
			Commit: func(th catalog.Theme) error { committedID = th.ID; return nil },
		})
		if err != nil || !committed || sel == nil || sel.ID != "boats" || committedID != "boats" {
			t.Fatalf("expected commit boats, got sel=%v committed=%v committedID=%q err=%v", sel, committed, committedID, err)
		}
		if len(previews) == 0 || previews[len(previews)-1] != "boats:/cache/boats.gif" {
			t.Fatalf("expected last preview to be boats with cached gif, got %v", previews)
		}
	})

	for _, cancelKey := range []KeyKind{KeyEsc, KeyCtrlC} {
		t.Run("cancel_reverts", func(t *testing.T) {
			term := newFakeTerminal(Key{Kind: KeyDown}, Key{Kind: cancelKey})
			reverted := false
			committedCalled := false

			sel, committed, err := RunWithTerminal(term, themes, Config{
				InitialTheme:   "aurora",
				InitialEnabled: true,
				BgOpacity:      0.35,
				DebounceDelay:  50 * time.Millisecond,
			}, Callbacks{
				ApplyPreview: func(th catalog.Theme, gif string) {},
				Commit:       func(th catalog.Theme) error { committedCalled = true; return nil },
				Revert:       func() error { reverted = true; return nil },
			})
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if committed || sel != nil || committedCalled {
				t.Fatalf("cancel must not commit: sel=%v committed=%v committedCalled=%v", sel, committed, committedCalled)
			}
			if !reverted {
				t.Fatalf("expected Revert callback on cancel")
			}
		})
	}
}

func TestPickerDebounceCancellationAndEnterWait(t *testing.T) {
	themes := sampleThemes()

	t.Run("slow_render_finishing_after_esc_does_not_call_apply_preview", func(t *testing.T) {
		term := newFakeTerminal()
		renderStarted := make(chan string, 2)
		releaseRender := make(chan struct{})
		renderDone := make(chan struct{})

		var mu sync.Mutex
		var previewGifs []string
		reverted := false

		go func() {
			// Move from aurora -> jelly (uncached), wait until RenderGif starts, then press Esc.
			term.keys <- Key{Kind: KeyDown}
			<-renderStarted
			term.keys <- Key{Kind: KeyEsc}
		}()

		_, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "aurora",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  15 * time.Millisecond,
		}, Callbacks{
			CachedGif: func(th catalog.Theme) (string, bool) { return "", false },
			ApplyPreview: func(th catalog.Theme, gif string) {
				mu.Lock()
				defer mu.Unlock()
				previewGifs = append(previewGifs, th.ID+":"+gif)
			},
			RenderGif: func(th catalog.Theme) (string, error) {
				renderStarted <- th.ID
				<-releaseRender
				defer close(renderDone)
				return "/rendered/" + th.ID + ".gif", nil
			},
			Revert: func() error {
				mu.Lock()
				defer mu.Unlock()
				reverted = true
				return nil
			},
		})
		if err != nil || committed {
			t.Fatalf("expected clean Esc exit, committed=%v err=%v", committed, err)
		}

		// Now let the slow RenderGif finish AFTER RunWithTerminal already reverted and exited!
		close(releaseRender)
		<-renderDone
		time.Sleep(25 * time.Millisecond)

		mu.Lock()
		defer mu.Unlock()
		if !reverted {
			t.Fatalf("expected Revert to have run")
		}
		for _, entry := range previewGifs {
			if entry == "jelly:/rendered/jelly.gif" {
				t.Fatalf("stale RenderGif called ApplyPreview after Esc: %v", previewGifs)
			}
		}
	})

	t.Run("slow_render_finishing_after_cursor_move_does_not_overwrite", func(t *testing.T) {
		term := newFakeTerminal()
		renderStarted := make(chan string, 2)
		releaseJelly := make(chan struct{})
		jellyDone := make(chan struct{})

		var mu sync.Mutex
		var previewCalls []string

		go func() {
			term.keys <- Key{Kind: KeyDown} // jelly (uncached)
			<-renderStarted
			term.keys <- Key{Kind: KeyDown} // boats (cached)
			time.Sleep(15 * time.Millisecond)
			close(releaseJelly)
			<-jellyDone
			time.Sleep(20 * time.Millisecond)
			term.keys <- Key{Kind: KeyEnter}
		}()

		sel, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "aurora",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  15 * time.Millisecond,
		}, Callbacks{
			CachedGif: func(th catalog.Theme) (string, bool) {
				if th.ID == "boats" {
					return "/cache/boats.gif", true
				}
				return "", false
			},
			ApplyPreview: func(th catalog.Theme, gif string) {
				mu.Lock()
				defer mu.Unlock()
				previewCalls = append(previewCalls, th.ID+":"+gif)
			},
			RenderGif: func(th catalog.Theme) (string, error) {
				renderStarted <- th.ID
				<-releaseJelly
				defer close(jellyDone)
				return "/rendered/" + th.ID + ".gif", nil
			},
			Commit: func(th catalog.Theme) error { return nil },
		})
		if err != nil || !committed || sel == nil || sel.ID != "boats" {
			t.Fatalf("expected commit boats, got sel=%v committed=%v err=%v", sel, committed, err)
		}
		mu.Lock()
		defer mu.Unlock()
		for _, entry := range previewCalls {
			if entry == "jelly:/rendered/jelly.gif" {
				t.Fatalf("stale jelly render overwrote boats preview: %v", previewCalls)
			}
		}
	})

	t.Run("enter_waits_for_matching_inflight_render_before_commit", func(t *testing.T) {
		term := newFakeTerminal()
		renderStarted := make(chan struct{})
		renderCompleted := false
		commitSawCompleted := false
		var mu sync.Mutex

		go func() {
			term.keys <- Key{Kind: KeyDown} // move to jelly
			<-renderStarted
			term.keys <- Key{Kind: KeyEnter}
		}()

		sel, committed, err := RunWithTerminal(term, themes, Config{
			InitialTheme:   "aurora",
			InitialEnabled: true,
			BgOpacity:      0.35,
			DebounceDelay:  15 * time.Millisecond,
		}, Callbacks{
			CachedGif:    func(th catalog.Theme) (string, bool) { return "", false },
			ApplyPreview: func(th catalog.Theme, gif string) {},
			RenderGif: func(th catalog.Theme) (string, error) {
				close(renderStarted)
				time.Sleep(40 * time.Millisecond)
				mu.Lock()
				renderCompleted = true
				mu.Unlock()
				return "/rendered/" + th.ID + ".gif", nil
			},
			Commit: func(th catalog.Theme) error {
				mu.Lock()
				commitSawCompleted = renderCompleted
				mu.Unlock()
				return nil
			},
		})
		if err != nil || !committed || sel == nil || sel.ID != "jelly" {
			t.Fatalf("expected commit jelly, got sel=%v committed=%v err=%v", sel, committed, err)
		}
		if !commitSawCompleted {
			t.Fatalf("expected Enter to wait for active matching RenderGif before calling Commit")
		}
	})
}

func TestPickerFailedCommitRevertsPreview(t *testing.T) {
	themes := sampleThemes()
	term := newFakeTerminal(Key{Kind: KeyDown}, Key{Kind: KeyEnter})
	previewed := false
	reverted := false

	sel, committed, err := RunWithTerminal(term, themes, Config{
		InitialTheme:   "aurora",
		InitialEnabled: true,
		BgOpacity:      0.35,
		DebounceDelay:  50 * time.Millisecond,
	}, Callbacks{
		ApplyPreview: func(th catalog.Theme, gif string) { previewed = true },
		Commit:       func(th catalog.Theme) error { return os.ErrPermission },
		Revert:       func() error { reverted = true; return nil },
	})
	if err == nil {
		t.Fatalf("expected commit error to propagate")
	}
	if committed || sel != nil {
		t.Fatalf("failed commit must not return committed=true or non-nil theme: sel=%v committed=%v", sel, committed)
	}
	if !previewed {
		t.Fatalf("expected preview before Enter")
	}
	if !reverted {
		t.Fatalf("expected Revert to run when Commit fails after preview")
	}
}
