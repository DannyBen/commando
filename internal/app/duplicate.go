package app

import (
	"gioui.org/layout"
	"github.com/dannyben/commando/internal/browser"
	"github.com/dannyben/commando/internal/feedback"
)

type duplicateRequest struct {
	target           *panelTransferTarget
	archiveLocations []browser.Location
	plan             *browser.DuplicatePlan
	name             string
	locations        []string
	owner            uintptr
}

func (p *panel) selectedPaths() []string {
	if !p.nativeFolder() && !p.drives {
		return nil
	}
	paths := make([]string, 0)
	for row := range p.items {
		if p.markable(row) && (len(p.marks) > 0 && p.marks[row] || len(p.marks) == 0 && row == p.selected) {
			paths = append(paths, p.entryPath(row))
		}
	}
	return paths
}

func (p *panel) selectedNames() []string {
	var names []string
	if len(p.marks) > 0 {
		for row, item := range p.items {
			if p.marks[row] && p.markable(row) {
				names = append(names, item.file.Name)
			}
		}
	} else if p.markable(p.selected) {
		names = append(names, p.items[p.selected].file.Name)
	}
	return names
}

func (v *view) duplicateSelected() {
	p := &v.panels[v.active]
	if !v.interaction.idle() || !duplicateReady(v) {
		return
	}
	paths := p.selectedPaths()
	var archive *archiveSelection
	var locations []browser.Location
	if p.archiveFolder != "" {
		archive = &archiveSelection{location: p.location(), names: p.selectedNames()}
		locations = v.archiveOperationLocations()
	}
	p.loading, p.prefix, v.transferPending = true, "", true
	snapshot := browser.FileClipboard{Paths: paths}
	if !v.loader.submit(loadRequest{panel: v.active, path: p.path, archiveFolder: p.archiveFolder, transfer: &transferRequest{
		locations: v.fileOperationLocations(), archiveLocations: locations, archive: archive, snapshot: &snapshot, duplicate: true, owner: v.ownerWindow}}) {
		p.loading, v.transferPending = false, false
	} else if archive != nil {
		v.operationProgress(v.active, "Copying archive entries")
	}
}

func (v *view) offerNameDraft(gtx layout.Context) {
	if v.pendingNameDraft == nil {
		return
	}
	result := v.pendingNameDraft
	panel := result.request.panel
	if panel != v.active {
		v.pendingNameDraft, v.transferPending = nil, false
		message := "Copy cancelled"
		if len(result.clipboard.ImagePNG) > 0 || result.request.fileDraft != nil && result.request.transfer != nil {
			message = "Paste cancelled"
		}
		if result.request.fileDraft != nil && result.request.transfer == nil {
			message = "Save cancelled"
		}
		v.announceResult(panel, feedback.Info, message)
		return
	}
	if !v.interaction.idle() {
		return
	}
	v.pendingNameDraft = nil
	p := &v.panels[panel]
	if draft := result.request.fileDraft; draft != nil {
		v.transferPending = false
		if draft.unpackArchive != "" {
			r := &nameSession{kind: nameUnpack, panel: panel, path: p.path, row: max(0, min(p.selected+1, len(p.items))), folder: true,
				unpackArchive: draft.unpackArchive, previousPosition: p.list.Position, previousReveal: p.reveal}
			v.beginName(gtx, r, draft.name, true)
		} else if len(draft.packPaths) > 0 {
			r := &nameSession{kind: namePack, panel: panel, path: p.path, row: max(0, min(p.selected+1, len(p.items))),
				packPaths: draft.packPaths, previousPosition: p.list.Position, previousReveal: p.reveal}
			v.beginName(gtx, r, draft.name, false)
		} else {
			v.beginFileDraft(gtx, panel, draft.name, draft.data)
		}
		return
	}
	if len(result.clipboard.ImagePNG) > 0 {
		v.transferPending = false
		v.beginFileDraft(gtx, panel, "file.png", result.clipboard.ImagePNG)
		return
	}
	source, name := result.duplicatePlan.DuplicateSubject()
	// Anchor to the copied source even when a different row is highlighted.
	if p.nativeFolder() {
		p.applyTransferredEntry(browser.TransferredItem{Entry: source, Replaced: true})
	}
	row := p.selected + 1
	for index, item := range p.items {
		if p.entryKey(item.file.Name) == p.entryKey(source.Name) {
			row = index + 1
			break
		}
	}
	r := &nameSession{kind: nameDuplicate, panel: panel, row: row, path: p.path, archiveFolder: p.archiveFolder, folder: source.Directory,
		duplicate: result.duplicatePlan, previousPosition: p.list.Position, previousReveal: p.reveal}
	r.transferTarget = result.request.transfer.target
	v.beginName(gtx, r, name, source.Directory)
}

func (l *directoryLoader) duplicateOperation(request loadRequest) loadResult {
	r := request.duplicate
	if r.plan != nil && r.plan.Archive != nil {
		return l.archiveDuplicateOperation(request, loadResult{request: request})
	}
	result := loadResult{request: request, locations: resolveFileLocations(r.locations)}
	nativeRequest, err := r.plan.Request(r.name, r.owner)
	if err != nil {
		result.err = err
		return result
	}
	nativeRequest.OpenFolders = result.locations
	result.transferred, result.err = l.transfer(nativeRequest)
	if result.transferred.Attempted {
		l.refreshTransferPanels(&result)
	}
	if len(result.transferred.Items) > 0 {
		result.created = result.transferred.Items[0].Entry
	}
	return result
}

func (v *view) applyDuplicate(result loadResult) {
	p := &v.panels[result.request.panel]
	for row, item := range p.items {
		if p.entryKey(item.file.Name) == p.entryKey(result.created.Name) {
			p.selected, p.reveal = row, true
			break
		}
	}
}
