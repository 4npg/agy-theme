package picker

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/agy/agy-theme/internal/catalog"
)

// KeyKind identifies normalized interactive key events.
type KeyKind int

const (
	KeyUnknown KeyKind = iota
	KeyUp
	KeyDown
	KeyPageUp
	KeyPageDown
	KeyEnter
	KeyEsc
	KeyCtrlC
	KeyTab
	KeyBackspace
	KeyRune
)

// Key is a single decoded terminal keystroke.
type Key struct {
	Kind KeyKind
	Rune rune
}

// Terminal abstracts raw console I/O so RunWithTerminal is 100% unit-testable.
type Terminal interface {
	Size() (width, height int)
	ReadKey() (Key, error)
	Write(s string)
	Close() error
}

// Callbacks connects the picker UI loop to GIF cache lookup, live WT preview, commit, and revert.
type Callbacks struct {
	CachedGif    func(catalog.Theme) (string, bool)
	ApplyPreview func(catalog.Theme, string)
	RenderGif    func(catalog.Theme) (string, error)
	Commit       func(catalog.Theme) error
	Revert       func() error
}

// Config configures the initial state and timing of RunWithTerminal.
type Config struct {
	InitialTheme   string
	InitialFilter  string
	InitialQuery   string
	InitialEnabled bool
	BgOpacity      float64
	DebounceDelay  time.Duration
}

func normalizeFilter(f string) string {
	switch strings.ToLower(strings.TrimSpace(f)) {
	case "dark":
		return "dark"
	case "light":
		return "light"
	default:
		return "all"
	}
}

func nextFilter(f string) string {
	switch normalizeFilter(f) {
	case "all":
		return "dark"
	case "dark":
		return "light"
	default:
		return "all"
	}
}

func fuzzyScore(candidate, query string) (int, bool) {
	cand := strings.ToLower(candidate)
	if cand == query {
		return 400, true
	}
	if strings.HasPrefix(cand, query) {
		return 300 - len(cand), true
	}
	if idx := strings.Index(cand, query); idx >= 0 {
		return 200 - idx, true
	}
	qRunes := []rune(query)
	cRunes := []rune(cand)
	qi := 0
	firstMatch := -1
	lastMatch := -1
	for ci, r := range cRunes {
		if r == qRunes[qi] {
			if firstMatch < 0 {
				firstMatch = ci
			}
			lastMatch = ci
			qi++
			if qi == len(qRunes) {
				span := lastMatch - firstMatch
				return 100 - span, true
			}
		}
	}
	return 0, false
}

// FilterThemes filters themes by polarity ("all"|"dark"|"light") and fuzzy-matches query against id and name.
func FilterThemes(themes []catalog.Theme, filter, query string) []catalog.Theme {
	mode := normalizeFilter(filter)
	q := strings.ToLower(strings.TrimSpace(query))

	type scored struct {
		theme catalog.Theme
		score int
	}

	out := make([]scored, 0, len(themes))
	for _, t := range themes {
		if mode == "dark" && t.Light {
			continue
		}
		if mode == "light" && !t.Light {
			continue
		}
		if q == "" {
			out = append(out, scored{theme: t, score: 0})
			continue
		}
		idScore, idOK := fuzzyScore(t.ID, q)
		nameScore, nameOK := fuzzyScore(t.Name, q)
		if !idOK && !nameOK {
			continue
		}
		best := idScore
		if !idOK || (nameOK && nameScore > best) {
			best = nameScore
		}
		out = append(out, scored{theme: t, score: best})
	}

	if q != "" {
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].score > out[j].score
		})
	}

	result := make([]catalog.Theme, len(out))
	for i, s := range out {
		result[i] = s.theme
	}
	return result
}

func hexSwatchANSI(hex string) string {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return "  "
	}
	r, err1 := strconv.ParseUint(h[0:2], 16, 8)
	g, err2 := strconv.ParseUint(h[2:4], 16, 8)
	b, err3 := strconv.ParseUint(h[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return "  "
	}
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm  \x1b[0m", r, g, b)
}

func renderFrame(term Terminal, filtered []catalog.Theme, cursor int, filter, query string, total int) {
	w, h := term.Size()
	if w < 40 {
		w = 40
	}
	if h < 10 {
		h = 10
	}
	visibleRows := h - 6
	if visibleRows < 4 {
		visibleRows = 4
	}

	start := 0
	if cursor >= visibleRows {
		start = cursor - visibleRows + 1
	}
	if start > len(filtered)-visibleRows {
		start = len(filtered) - visibleRows
	}
	if start < 0 {
		start = 0
	}
	end := start + visibleRows
	if end > len(filtered) {
		end = len(filtered)
	}

	var b strings.Builder
	b.WriteString("\x1b[H\x1b[2J")
	fmt.Fprintf(&b, "\x1b[1mAGY Theme Live Picker\x1b[0m  [%s] (%d/%d)\r\n", strings.ToUpper(filter), len(filtered), total)
	fmt.Fprintf(&b, "Search: %s_\r\n", query)
	b.WriteString(strings.Repeat("─", min(w-1, 72)) + "\r\n")

	if len(filtered) == 0 {
		b.WriteString("  (no matching themes)\r\n")
	} else {
		for i := start; i < end; i++ {
			t := filtered[i]
			polarity := "dark "
			if t.Light {
				polarity = "light"
			}
			swatch := hexSwatchANSI(t.Panel) + hexSwatchANSI(t.Accent)
			if i == cursor {
				fmt.Fprintf(&b, "\x1b[7m > %-13s  %-18s  %s \x1b[0m %s\r\n", t.ID, t.Name, polarity, swatch)
			} else {
				fmt.Fprintf(&b, "   %-13s  %-18s  %s  %s\r\n", t.ID, t.Name, polarity, swatch)
			}
		}
	}

	b.WriteString(strings.Repeat("─", min(w-1, 72)) + "\r\n")
	b.WriteString("↑/↓ Move  PgUp/PgDn Jump  Tab Filter  Enter Apply  Esc Cancel\r\n")
	term.Write(b.String())
}

// RunWithTerminal runs the interactive live-preview theme picker against term.
func RunWithTerminal(term Terminal, themes []catalog.Theme, cfg Config, cb Callbacks) (*catalog.Theme, bool, error) {
	debounce := cfg.DebounceDelay
	if debounce <= 0 {
		debounce = 120 * time.Millisecond
	}

	term.Write("\x1b[?1049h\x1b[?25l")
	defer term.Write("\x1b[?25h\x1b[?1049l")

	filter := normalizeFilter(cfg.InitialFilter)
	query := strings.TrimSpace(cfg.InitialQuery)
	filtered := FilterThemes(themes, filter, query)

	cursor := 0
	if cfg.InitialTheme != "" {
		for i, t := range filtered {
			if t.ID == cfg.InitialTheme {
				cursor = i
				break
			}
		}
	}

	var mu sync.Mutex
	var wtMu sync.Mutex
	var seq uint64
	var closed bool
	var activeRenderTheme string
	var activeRenderDone chan struct{}
	var cancelDebounce chan struct{}

	cancelPendingLocked := func() {
		if cancelDebounce != nil {
			close(cancelDebounce)
			cancelDebounce = nil
		}
	}

	lastPreviewedID := ""
	if cfg.InitialEnabled && len(filtered) > 0 && filtered[cursor].ID == cfg.InitialTheme {
		lastPreviewedID = cfg.InitialTheme
	}

	triggerPreview := func(target catalog.Theme) {
		if target.ID == lastPreviewedID {
			return
		}
		lastPreviewedID = target.ID

		mu.Lock()
		seq++
		mySeq := seq
		cancelPendingLocked()
		mu.Unlock()

		var cachedPath string
		hasCached := false
		if cfg.BgOpacity > 0 && cb.CachedGif != nil {
			cachedPath, hasCached = cb.CachedGif(target)
		}

		if cb.ApplyPreview != nil {
			wtMu.Lock()
			cb.ApplyPreview(target, cachedPath)
			wtMu.Unlock()
		}

		if cfg.BgOpacity > 0 && !hasCached && cb.RenderGif != nil {
			stopCh := make(chan struct{})
			mu.Lock()
			if closed || seq != mySeq {
				mu.Unlock()
				return
			}
			cancelDebounce = stopCh
			mu.Unlock()

			go func(expectedSeq uint64, th catalog.Theme, cancel <-chan struct{}) {
				timer := time.NewTimer(debounce)
				defer timer.Stop()
				select {
				case <-cancel:
					return
				case <-timer.C:
				}

				doneCh := make(chan struct{})
				mu.Lock()
				if closed || seq != expectedSeq {
					mu.Unlock()
					return
				}
				activeRenderTheme = th.ID
				activeRenderDone = doneCh
				mu.Unlock()

				gifPath, err := cb.RenderGif(th)

				mu.Lock()
				if activeRenderDone == doneCh {
					activeRenderTheme = ""
					activeRenderDone = nil
				}
				shouldApply := !closed && seq == expectedSeq && err == nil && gifPath != ""
				mu.Unlock()
				close(doneCh)

				if shouldApply && cb.ApplyPreview != nil {
					wtMu.Lock()
					mu.Lock()
					stillValid := !closed && seq == expectedSeq
					mu.Unlock()
					if stillValid {
						cb.ApplyPreview(th, gifPath)
					}
					wtMu.Unlock()
				}
			}(mySeq, target, stopCh)
		}
	}

	if len(filtered) > 0 {
		triggerPreview(filtered[cursor])
	}

	revertAndExit := func() (*catalog.Theme, bool, error) {
		mu.Lock()
		closed = true
		seq++
		cancelPendingLocked()
		mu.Unlock()

		if cb.Revert != nil {
			wtMu.Lock()
			err := cb.Revert()
			wtMu.Unlock()
			if err != nil {
				return nil, false, err
			}
		}
		return nil, false, nil
	}

	for {
		renderFrame(term, filtered, cursor, filter, query, len(themes))
		key, err := term.ReadKey()
		if err != nil {
			return revertAndExit()
		}

		switch key.Kind {
		case KeyEsc, KeyCtrlC:
			return revertAndExit()

		case KeyEnter:
			if len(filtered) == 0 {
				continue
			}
			chosen := filtered[cursor]
			mu.Lock()
			closed = true
			seq++
			var waitDone <-chan struct{}
			if activeRenderTheme == chosen.ID {
				waitDone = activeRenderDone
			}
			cancelPendingLocked()
			mu.Unlock()

			if waitDone != nil {
				<-waitDone
			}
			if cb.Commit != nil {
				wtMu.Lock()
				commitErr := cb.Commit(chosen)
				if commitErr != nil && cb.Revert != nil {
					_ = cb.Revert()
				}
				wtMu.Unlock()
				if commitErr != nil {
					return nil, false, commitErr
				}
			}
			return &chosen, true, nil

		case KeyUp:
			if len(filtered) > 0 && cursor > 0 {
				cursor--
				triggerPreview(filtered[cursor])
			}

		case KeyDown:
			if len(filtered) > 0 && cursor < len(filtered)-1 {
				cursor++
				triggerPreview(filtered[cursor])
			}

		case KeyPageUp:
			if len(filtered) > 0 {
				cursor -= 8
				if cursor < 0 {
					cursor = 0
				}
				triggerPreview(filtered[cursor])
			}

		case KeyPageDown:
			if len(filtered) > 0 {
				cursor += 8
				if cursor >= len(filtered) {
					cursor = len(filtered) - 1
				}
				triggerPreview(filtered[cursor])
			}

		case KeyTab:
			filter = nextFilter(filter)
			filtered = FilterThemes(themes, filter, query)
			cursor = 0
			if len(filtered) > 0 {
				triggerPreview(filtered[cursor])
			}

		case KeyBackspace:
			runes := []rune(query)
			if len(runes) > 0 {
				query = string(runes[:len(runes)-1])
				filtered = FilterThemes(themes, filter, query)
				cursor = 0
				if len(filtered) > 0 {
					triggerPreview(filtered[cursor])
				}
			}

		case KeyRune:
			if unicode.IsPrint(key.Rune) {
				query += string(key.Rune)
				filtered = FilterThemes(themes, filter, query)
				cursor = 0
				if len(filtered) > 0 {
					triggerPreview(filtered[cursor])
				}
			}
		}
	}
}
