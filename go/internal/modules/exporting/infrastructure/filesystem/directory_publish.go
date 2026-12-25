//go:build linux || windows

package filesystem

import (
	"errors"
	"os"

	exportdomain "comicatlas.local/backend/internal/modules/exporting/domain"
	"comicatlas.local/backend/internal/platform/relocate"
)

const directoryPublishSupported = true

func renameDirectoryNoReplace(source, target *os.File, name string, expected os.FileInfo) error {
	err := relocate.NoReplaceDirectory(source, target, name, expected)
	if errors.Is(err, relocate.ErrNameTooLong) {
		return exportdomain.ErrValidation
	}
	if errors.Is(err, os.ErrInvalid) {
		return exportdomain.ErrManifest
	}
	return err
}
