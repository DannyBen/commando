package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gioui.org/io/key"
	"github.com/dannyben/commando/internal/browser"
)

func TestTextPasteSavesCapturedContentsWithoutFormatDetection(t *testing.T) {
	for _, tc := range []struct {
		name, text, filename string
		palette              bool
	}{
		{"plain", " \tשלום 世界 🎵\r\nsecond line\n\t ", "notes.md", false},
		{"JSON", "{\n  \"answer\": 42\n}\n", "notes.txt", true},
		{"SVG", "<svg xmlns=\"http://www.w3.org/2000/svg\"><path d=\"M0 0\"/></svg>", "notes.txt", false},
		{"whitespace", " \t\r\n\n ", "notes.txt", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, root, _ := clipboardView(t)
			current := tc.text
			v.loader.readClipboard = func() (browser.FileClipboard, error) {
				return browser.FileClipboard{Text: current}, nil
			}
			router, send := clipboardFrames(v)
			if tc.palette {
				send(pressed("`"), key.EditEvent{Text: "Actions Paste"})
				send(pressed(key.NameReturn))
			} else {
				send(modified("V", key.ModCtrl))
			}
			waitLoaded(t, v, 0)
			send()
			if n := v.nameInteraction(); n == nil || n.kind != nameCreateFile || v.nameEditor.Text() != "file.txt" || v.nameEditor.SelectedText() != "file" || !router.Source().Focused(&v.nameEditor) {
				t.Fatal("text did not open the shared TXT filename draft")
			}
			if _, err := os.Stat(filepath.Join(root, "file.txt")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("text saved before confirmation")
			}
			current = "clipboard replaced during naming"
			send(replaceCreate(v, tc.filename), pressed(key.NameReturn))
			waitCreated(t, v)
			send()
			if data, err := os.ReadFile(filepath.Join(root, tc.filename)); err != nil || string(data) != tc.text {
				t.Fatalf("saved text changed: %q, %v", data, err)
			}
			for _, index := range []int{0, 2} {
				if !slices.ContainsFunc(v.panels[index].items, func(e entry) bool {
					return e.name == tc.filename && e.file.Bytes == int64(len(tc.text))
				}) {
					t.Fatal("created text missing from destination or alias listing")
				}
			}
			if current != "clipboard replaced during naming" || v.nameInteraction() != nil || v.transferPending || v.mutationsBusy() {
				t.Fatal("paste changed clipboard or retained ownership")
			}
		})
	}
}

func TestTextPasteCancelAndCollisionRetry(t *testing.T) {
	for _, retry := range []bool{false, true} {
		v, root, _ := clipboardView(t)
		const captured = "  captured text\r\n"
		v.loader.readClipboard = func() (browser.FileClipboard, error) {
			return browser.FileClipboard{Text: captured}, nil
		}
		send, _ := panelInputFrames(v)
		send(modified("V", key.ModCtrl))
		waitLoaded(t, v, 0)
		send()
		if !retry {
			send(pressed(key.NameEscape))
			if _, err := os.Stat(filepath.Join(root, "file.txt")); !errors.Is(err, os.ErrNotExist) || v.nameInteraction() != nil || v.transferPending {
				t.Fatal("cancel created text file or retained draft")
			}
			continue
		}
		if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("existing"), 0600); err != nil {
			t.Fatal(err)
		}
		send(pressed(key.NameReturn))
		waitCreated(t, v)
		send()
		if n := v.nameInteraction(); n == nil || n.pending || !errors.Is(n.err, os.ErrExist) {
			t.Fatal("collision discarded text draft")
		}
		if data, _ := os.ReadFile(filepath.Join(root, "file.txt")); string(data) != "existing" {
			t.Fatal("collision replaced existing file")
		}
		send(replaceCreate(v, "retry.txt"), pressed(key.NameReturn))
		waitCreated(t, v)
		send()
		if data, err := os.ReadFile(filepath.Join(root, "retry.txt")); err != nil || string(data) != captured {
			t.Fatal("retry lost captured text", err)
		}
	}
}
