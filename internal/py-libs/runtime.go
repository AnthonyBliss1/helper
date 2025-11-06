package internal

import (
	"github.com/anthonybliss1/helper/internal/py-libs/data"
	"github.com/kluctl/go-embed-python/embed_util"
	"github.com/kluctl/go-embed-python/python"
)

// NewPDFPython boots the embedded interpreter and makes pdftext importable
func NewPDFPython() (*python.EmbeddedPython, *embed_util.EmbeddedFiles, error) {
	ep, err := python.NewEmbeddedPython("helper-pdf")
	if err != nil {
		return nil, nil, err
	}

	ef, err := embed_util.NewEmbeddedFiles(data.Data, "py-libs")
	if err != nil {
		ep.Cleanup()
		return nil, nil, err
	}

	path := ef.GetExtractedPath()

	ep.AddPythonPath(path)

	return ep, ef, nil
}
