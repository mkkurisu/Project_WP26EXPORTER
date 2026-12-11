package main

import (
	"errors"
	"sync/atomic"

	"github.com/mkkurisu/NekoParse/core/importer"
	"github.com/mkkurisu/NekoParse/core/models"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const importProgressEvent = "import-progress"

var importBusy atomic.Bool

var errImportBusy = errors.New("another import is already running")

func (a *App) progressFunc() importer.ProgressFunc {
	return func(p models.ImportProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, importProgressEvent, p)
		}
	}
}

// ImportZip imports a WhatsApp ZIP export into the managed chats directory.
func (a *App) ImportZip(path string) (models.ImportSummary, error) {
	database, chatsDir, err := a.requireDB()
	if err != nil {
		return models.ImportSummary{}, err
	}
	if !importBusy.CompareAndSwap(false, true) {
		return models.ImportSummary{}, errImportBusy
	}
	defer importBusy.Store(false)
	return importer.ImportZip(a.ctx, database, chatsDir, path, a.progressFunc())
}

// ImportFolder imports an extracted export folder; copyMedia=false links media in place.
func (a *App) ImportFolder(path string, copyMedia bool) (models.ImportSummary, error) {
	database, chatsDir, err := a.requireDB()
	if err != nil {
		return models.ImportSummary{}, err
	}
	if !importBusy.CompareAndSwap(false, true) {
		return models.ImportSummary{}, errImportBusy
	}
	defer importBusy.Store(false)
	return importer.ImportFolder(a.ctx, database, chatsDir, path, copyMedia, a.progressFunc())
}
