package app

import (
	"errors"
	"path/filepath"

	"github.com/dannyben/commando/internal/browser"
)

func (l *directoryLoader) fileOperation(request loadRequest) loadResult {
	result := loadResult{request: request}
	locations := []string(nil)
	if request.clipboard != nil {
		locations = request.clipboard.locations
	} else {
		locations = request.transfer.locations
	}
	result.locations = resolveFileLocations(locations)
	if capture := request.clipboard; capture != nil {
		if capture.archive != nil {

			reference, err := browser.CaptureArchiveClipboard(capture.archive.location, capture.archive.names)
			if err != nil {
				result.err = err
				return result
			}
			reference.Move = capture.move
			result.clipboard, result.err = l.writeArchiveClipboard(reference)
			return result
		}
		paths := make([]string, 0, len(capture.paths))
		for _, path := range capture.paths {
			resolved, err := browser.ResolveOperationPath(path)
			if err != nil {
				result.err = err
				return result
			}
			parent, err := filepath.EvalSymlinks(filepath.Dir(resolved))
			if err != nil {
				result.err = err
				return result
			}
			paths = append(paths, filepath.Join(parent, filepath.Base(resolved)))
		}
		result.clipboard, result.err = l.writeClipboard(paths, capture.move)
		return result
	}

	// Work with a local transfer plan, preserving the original request for
	// completion/clipboard ownership and reconciliation.
	operation := request
	transfer := *request.transfer
	operation.transfer = &transfer
	var snapshot browser.FileClipboard
	if transfer.snapshot != nil {
		snapshot = *transfer.snapshot
	} else if transfer.archive == nil {
		snapshot, result.err = l.readClipboard()
	}
	if result.err != nil {
		return result
	}
	if snapshot.Shell {
		if transfer.shortcuts || request.archiveFolder != "" {
			result.err = errors.ErrUnsupported
			return result
		}
		result.clipboard = snapshot
		result.transferred, result.err = l.transfer(browser.TransferRequest{ShellClipboard: &snapshot.Sequence, Directory: request.path, Owner: transfer.owner})
		if result.transferred.Attempted {
			l.refreshTransferPanels(&result)
		}
		return result
	}
	if transfer.duplicate && transfer.archive != nil {
		return l.archiveDuplicateOperation(operation, result)
	}
	if snapshot.Archive != nil {
		if transfer.shortcuts {
			result.err = errors.ErrUnsupported
			return result
		}
		transfer.archive = &archiveSelection{location: snapshot.Archive.Location, names: snapshot.Archive.Names, reference: snapshot.Archive}
		result.clipboard = snapshot
	}
	if snapshot.Move && (request.archiveFolder != "" || transfer.archive != nil) {
		result.clipboard = snapshot
		if request.archiveFolder != "" {
			return l.moveIntoArchive(operation, result, snapshot)
		}
		l.reportArchiveProgress(request, "Moving archive entries")
		return l.moveArchiveOut(operation, result, snapshot)
	}
	if request.archiveFolder != "" {
		if len(snapshot.Paths) > 0 {
			result.clipboard = snapshot
		}
		transfer.snapshot = &snapshot
		return l.archiveAddOperation(operation, result)
	}
	if transfer.archive != nil {
		l.reportArchiveProgress(request, "Extracting archive")
		return l.archiveCopyOperation(operation, result)
	}
	if !request.transfer.shortcuts && len(snapshot.ImagePNG) > 0 && len(snapshot.Paths) == 0 {
		result.clipboard = snapshot
		return result
	}
	if !request.transfer.shortcuts && len(snapshot.Paths) == 0 {
		if name, data := browser.URLShortcut(snapshot.Text); name != "" {
			result.request.fileDraft = &fileDraftRequest{name: name, data: data}
			return result
		}
		if snapshot.Text != "" {
			result.request.fileDraft = &fileDraftRequest{name: "file.txt", data: []byte(snapshot.Text)}
			return result
		}
	}
	if len(snapshot.Paths) == 0 {
		result.err = browser.ErrNoClipboardFiles
		return result
	}
	// File selections take precedence over alternate image or text representations.
	snapshot.ImagePNG = nil
	snapshot.Text = ""
	result.clipboard, result.transferMove = snapshot, snapshot.Move
	if request.transfer.shortcuts {
		result.transferMove = false
		result.transferred, result.err = l.createShortcuts(snapshot.Paths, request.path)
		if result.transferred.Attempted {
			l.refreshTransferPanels(&result)
		}
		return result
	}
	sameFolder, err := browser.SourcesInDirectory(snapshot.Paths, request.path)
	if err != nil {
		result.err = err
		return result
	}
	if sameFolder && snapshot.Move {
		result.alreadyHere = true
		return result
	}
	duplicate := request.transfer.duplicate || sameFolder
	if duplicate && len(snapshot.Paths) == 1 {
		result.duplicatePlan, result.err = browser.PlanDuplicate(snapshot.Paths, request.path)
		return result
	}
	native := browser.TransferRequest{Paths: snapshot.Paths, Directory: request.path, Move: snapshot.Move, Duplicate: duplicate, Owner: request.transfer.owner, OpenFolders: result.locations}
	result.transferred, result.err = l.transfer(native)
	var moved []string
	for _, item := range result.transferred.Items {
		if item.Moved {
			moved = append(moved, item.Source)
		}
	}
	if len(moved) > 0 && request.transfer.snapshot == nil {
		result.clipboard, result.clipboardErr = l.completeClipboard(snapshot, moved)
	}
	if result.transferred.Attempted {
		l.refreshTransferPanels(&result)
	}
	return result
}

func (l *directoryLoader) archiveCopyOperation(request loadRequest, result loadResult) loadResult {
	selection := request.transfer.archive
	stage, err := selection.stage()
	if err != nil {
		result.err = err
		return result
	}
	result.transferred, result.err = l.transfer(browser.TransferRequest{
		Paths: stage.Paths, Directory: request.path, Owner: request.transfer.owner, OpenFolders: result.locations,
	})
	// Remove temporary sources before reading open folders: the destination may
	// itself be the system temporary directory.
	stage.Close()
	if result.transferred.Attempted {
		l.refreshTransferPanels(&result)
	}
	return result
}
