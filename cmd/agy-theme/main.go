package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/agy/agy-theme/internal/catalog"
	"github.com/agy/agy-theme/internal/cli"
	"github.com/agy/agy-theme/internal/hooks"
	"github.com/agy/agy-theme/internal/picker"
	"github.com/agy/agy-theme/internal/render"
	"github.com/agy/agy-theme/internal/state"
	"github.com/agy/agy-theme/internal/statusline"
	"github.com/agy/agy-theme/internal/wt"
)

func pluginRootFromExecutableWithEval(exe string, evalSymlinks func(string) (string, error)) string {
	if exe == "" {
		return ""
	}
	if evalSymlinks != nil {
		if resolved, err := evalSymlinks(exe); err == nil && resolved != "" {
			exe = resolved
		}
	}
	dir := filepath.Dir(exe)
	if strings.EqualFold(filepath.Base(dir), "bin") {
		return filepath.Dir(dir)
	}
	return dir
}

func pluginRootFromExecutable(exe string) string {
	return pluginRootFromExecutableWithEval(exe, filepath.EvalSymlinks)
}

func resolveBinaryPluginRoot(env state.Env) string {
	exe, _ := os.Executable()
	fallback := pluginRootFromExecutable(exe)
	return state.ResolvePluginRoot(fallback, env)
}

func readStdinSafely(stdin io.Reader) []byte {
	if stdin == nil {
		return nil
	}
	if f, ok := stdin.(*os.File); ok {
		if info, err := f.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
			return nil
		}
	}
	raw, err := io.ReadAll(stdin)
	if err != nil {
		return nil
	}
	return raw
}

func buildPickerCallbacks(st state.State, opts cli.Options, commitOut *string) picker.Callbacks {
	env := opts.Env
	paths := state.GetConfigPaths(env)
	wtPath := wt.GetWtSettingsPath(env)

	_, backupStatErr := os.Stat(paths.WtBackupPath)
	hadWtBackupBefore := backupStatErr == nil

	var origWtMap map[string]any
	if !st.Enabled && hadWtBackupBefore && wtPath != "" {
		origWtMap, _ = state.ReadJSONMap(wtPath)
	}

	var pickerCreatedBackup atomic.Bool

	glyphs := st.Glyphs
	if glyphs == "" {
		glyphs = "ascii"
	}

	return picker.Callbacks{
		CachedGif: func(th catalog.Theme) (string, bool) {
			return render.CachedWallpaperGif(render.GifOptions{
				Theme:         th,
				Glyphs:        glyphs,
				Animated:      st.Animated,
				WallpapersDir: paths.WallpapersDir,
				Env:           env,
			})
		},
		ApplyPreview: func(th catalog.Theme, gifPath string) {
			_, _, _ = wt.BackupAndUpdateWtSettings(th, gifPath, st.BgOpacity, env)
			if !hadWtBackupBefore {
				if _, err := os.Stat(paths.WtBackupPath); err == nil {
					pickerCreatedBackup.Store(true)
				}
			}
		},
		RenderGif: func(th catalog.Theme) (string, error) {
			gifPath, _, err := render.EnsureWallpaperGif(render.GifOptions{
				Theme:         th,
				Glyphs:        glyphs,
				Animated:      st.Animated,
				WallpapersDir: paths.WallpapersDir,
				Env:           env,
			})
			return gifPath, err
		},
		Commit: func(th catalog.Theme) error {
			res := cli.RunThemeCommand([]string{th.ID}, opts)
			if commitOut != nil {
				*commitOut = res.Output
			}
			if res.ExitCode != 0 {
				return errors.New(res.Output)
			}
			return nil
		},
		Revert: func() error {
			if st.Enabled {
				origTheme := catalog.GetTheme(st.Theme)
				if origTheme == nil {
					origTheme = catalog.GetTheme("jelly")
				}
				if origTheme != nil {
					gifPath := ""
					if st.BgOpacity > 0 {
						gifPath, _ = render.CachedWallpaperGif(render.GifOptions{
							Theme:         *origTheme,
							Glyphs:        glyphs,
							Animated:      st.Animated,
							WallpapersDir: paths.WallpapersDir,
							Env:           env,
						})
					}
					_, _, err := wt.BackupAndUpdateWtSettings(*origTheme, gifPath, st.BgOpacity, env)
					return err
				}
				return nil
			}
			if pickerCreatedBackup.Load() {
				wt.RestoreWtSettings(env)
				return nil
			}
			if origWtMap != nil && wtPath != "" {
				return state.WriteJSONAtomic(wtPath, origWtMap, 4)
			}
			return nil
		},
	}
}

func runInteractivePick(args []string, stdout io.Writer, opts cli.Options) int {
	term, err := picker.OpenTerminal()
	if err != nil {
		res := cli.RunThemeCommand(append([]string{"pick"}, args...), opts)
		if res.Output != "" {
			_, _ = io.WriteString(stdout, res.Output+"\n")
		}
		return res.ExitCode
	}
	defer func() { _ = term.Close() }()

	st := state.LoadState(opts.Env)
	filter := "all"
	query := ""
	if len(args) > 0 {
		first := strings.ToLower(strings.TrimSpace(args[0]))
		if first == "dark" || first == "light" || first == "all" {
			filter = first
			if len(args) > 1 {
				query = strings.Join(args[1:], " ")
			}
		} else {
			query = strings.Join(args, " ")
		}
	}

	var commitOut string
	cb := buildPickerCallbacks(st, opts, &commitOut)
	_, committed, runErr := picker.RunWithTerminal(term, catalog.LoadCatalog(), picker.Config{
		InitialTheme:   st.Theme,
		InitialFilter:  filter,
		InitialQuery:   query,
		InitialEnabled: st.Enabled,
		BgOpacity:      st.BgOpacity,
	}, cb)
	_ = term.Close()

	if runErr != nil {
		_, _ = io.WriteString(stdout, runErr.Error()+"\n")
		return 1
	}
	if committed && commitOut != "" {
		_, _ = io.WriteString(stdout, commitOut+"\n")
	}
	return 0
}

func runMain(args []string, stdin io.Reader, stdout io.Writer, env state.Env, pluginRoot string) int {
	if env == nil {
		env = state.OSEnv()
	}
	if pluginRoot == "" {
		pluginRoot = state.ResolvePluginRoot("", env)
	}
	opts := cli.Options{Env: env, PluginRoot: pluginRoot}

	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "_render-bg":
			return cli.RunRenderBackground(args[1:], opts)

		case "pick", "picker", "select":
			if stdin == os.Stdin && stdout == os.Stdout && picker.IsInteractiveTTY() {
				return runInteractivePick(args[1:], stdout, opts)
			}

		case "hook":
			raw := readStdinSafely(stdin)
			sub := ""
			if len(args) > 1 {
				sub = strings.ToLower(args[1])
			}
			var out []byte
			switch sub {
			case "pre-invocation":
				out = hooks.RunPreInvocation(raw, opts)
			case "session-start":
				out = hooks.RunSessionStart(raw, opts)
			default:
				out = []byte("{}")
			}
			_, _ = stdout.Write(out)
			return 0

		case "statusline":
			raw := readStdinSafely(stdin)
			if out := statusline.RenderStatusLine(raw, env, 0); out != "" {
				_, _ = io.WriteString(stdout, out)
			}
			return 0

		case "title":
			raw := readStdinSafely(stdin)
			if out := statusline.RenderTitle(raw); out != "" {
				_, _ = io.WriteString(stdout, out+"\n")
			}
			return 0
		}
	}

	cliArgs := args
	if len(args) == 1 && args[0] == "-" {
		raw := readStdinSafely(stdin)
		cliArgs = strings.Fields(string(raw))
	}

	res := cli.RunThemeCommand(cliArgs, opts)
	if res.Output != "" {
		_, _ = io.WriteString(stdout, res.Output+"\n")
	}
	return res.ExitCode
}

func main() {
	env := state.OSEnv()
	pluginRoot := resolveBinaryPluginRoot(env)
	os.Exit(runMain(os.Args[1:], os.Stdin, os.Stdout, env, pluginRoot))
}
