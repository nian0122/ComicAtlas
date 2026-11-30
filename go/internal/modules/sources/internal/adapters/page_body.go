package adapters

import (
	"errors"
	"fmt"
	"io"

	"comicatlas.local/backend/internal/modules/sources/domain"
	"comicatlas.local/backend/internal/modules/sources/internal/fetch"
)

type pageBody struct{ io.ReadCloser }

func (body pageBody) Read(buffer []byte) (int, error) {
	n, err := body.ReadCloser.Read(buffer)
	if errors.Is(err, fetch.ErrOversize) {
		return n, fmt.Errorf("%w: %w", domain.ErrPageTooLarge, err)
	}
	return n, err
}

func wrapPageBody(body io.ReadCloser) io.ReadCloser {
	if body == nil {
		return nil
	}
	return pageBody{ReadCloser: body}
}
