package application

import (
	"encoding/json"
	"errors"
	"os"
	"path"

	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
)

const (
	stagingManifestVersion = 1
	stagingManifestName    = "manifest.json"
)

var errTargetResidue = errors.New("下载目标已存在但缺少续传清单")

func stagingTaskDir(taskID string) string {
	return path.Join("staging/online", taskID)
}

func readStagingManifest(root *os.Root, taskID string) (stagingManifest, bool, error) {
	file, err := root.Open(path.Join(stagingTaskDir(taskID), stagingManifestName))
	if errors.Is(err, os.ErrNotExist) {
		return stagingManifest{}, false, nil
	}
	if err != nil {
		return stagingManifest{}, false, err
	}
	defer file.Close()
	var manifest stagingManifest
	if err = json.NewDecoder(file).Decode(&manifest); err != nil {
		return stagingManifest{}, false, err
	}
	if manifest.Version != stagingManifestVersion {
		return stagingManifest{}, false, nil
	}
	return manifest, true, nil
}

func writeStagingManifest(root *os.Root, taskID string, manifest stagingManifest) error {
	directory := stagingTaskDir(taskID)
	if err := root.MkdirAll(directory, 0o750); err != nil {
		return err
	}
	temporary := path.Join(directory, stagingManifestName+".tmp")
	final := path.Join(directory, stagingManifestName)
	file, err := root.Create(temporary)
	if err != nil {
		return err
	}
	encodeErr := json.NewEncoder(file).Encode(manifest)
	closeErr := file.Close()
	if encodeErr != nil || closeErr != nil {
		_ = root.Remove(temporary)
		if encodeErr != nil {
			return encodeErr
		}
		return closeErr
	}
	return root.Rename(temporary, final)
}

func manifestMatches(manifest stagingManifest, ref ingestiondomain.OnlineChapterRef, comicID, chapterID string) bool {
	return manifest.SourceID == ref.SourceID && manifest.WorkKey == ref.WorkKey &&
		manifest.ChapterKey == ref.ChapterKey && manifest.ComicID == comicID && manifest.ChapterID == chapterID
}

func (manifest *stagingManifest) page(index int) (stagingPage, bool) {
	for position := range manifest.Pages {
		if manifest.Pages[position].Index == index {
			return manifest.Pages[position], true
		}
	}
	return stagingPage{}, false
}

func (manifest *stagingManifest) set(page stagingPage) {
	for position := range manifest.Pages {
		if manifest.Pages[position].Index == page.Index {
			manifest.Pages[position] = page
			return
		}
	}
	manifest.Pages = append(manifest.Pages, page)
}
