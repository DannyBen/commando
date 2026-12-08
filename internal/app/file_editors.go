package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dannyben/commando/internal/feedback"
	"github.com/dannyben/commando/internal/settings"
)

type editorRequest struct {
	launches  []settings.EditorLaunch
	unmatched int
	compare   bool
}

func (p *panel) nativeFilePath(row int) string {
	if !p.nativeFolder() || p.loading || row < 0 || row >= len(p.items) {
		return ""
	}
	item := p.items[row].file
	if item.Parent || item.Directory || item.Path != "" {
		return ""
	}
	return filepath.Join(p.path, item.Name)
}

func (p *panel) selectedEditorFiles() []string {
	if !p.nativeFolder() {
		return nil
	}
	var files []string
	marked := len(p.marks) > 0
	for i, item := range p.items {
		if marked && !p.marks[i] || !marked && i != p.selected {
			continue
		}
		if item.file.Parent || item.file.Directory || item.file.Path != "" {
			continue
		}
		files = append(files, filepath.Join(p.path, item.file.Name))
	}
	return files
}
func editorReady(v *view) bool {
	return folderReady(v) && v.loader != nil && v.canOfferInteraction(v.active, actionMutation) && len(v.panels[v.active].selectedEditorFiles()) > 0
}
func (v *view) editSelectedFiles() {
	if !v.interaction.idle() || !editorReady(v) {
		return
	}
	p := &v.panels[v.active]
	launches, unmatched, err := settings.EditorLaunches(v.settingsValues.EditorRules(), p.selectedEditorFiles())
	if err != nil {
		v.announceResult(v.active, feedback.Error, "Invalid editor arguments")
		return
	}
	if len(launches) == 0 {
		v.announceResult(v.active, feedback.Warning, "No matching editor")
		return
	}
	request := loadRequest{panel: v.active, path: p.path, editor: &editorRequest{launches: launches, unmatched: unmatched}}
	if v.loader.submit(request) {
		p.loading = true
	}
}
func (v *view) acceptEditorLaunch(result loadResult) {
	p := &v.panels[result.request.panel]
	p.loading = false
	if result.request.editor.compare {
		if result.err != nil {
			message := "Cannot start compare program"
			if errors.Is(result.err, os.ErrPermission) {
				message = "Compare program access denied"
			}
			v.announceResult(result.request.panel, feedback.Error, message)
		} else {
			v.announceResult(result.request.panel, feedback.Success, "Files sent to compare program")
		}
		return
	}
	switch {
	case result.err != nil:
		message := "Cannot start editor"
		if result.editorsStarted > 0 {
			message = "Some editors failed to start"
		} else if errors.Is(result.err, os.ErrPermission) {
			message = "Editor access denied"
		}
		v.announceResult(result.request.panel, feedback.Error, message)
	case result.request.editor.unmatched > 0:
		v.announceResult(result.request.panel, feedback.Warning, fmt.Sprintf("%d files lack editor", result.request.editor.unmatched))
	default:
		v.announceResult(result.request.panel, feedback.Success, "Files sent to editor")
	}
}
