package handlers

import (
	"archive/zip"
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestHandleDecompressIssueReport(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "report.zip")
	require.NoError(t, err)
	archive := zip.NewWriter(part)
	entry, err := archive.Create("issue_report.json")
	require.NoError(t, err)
	_, err = entry.Write([]byte(`{"description":"it broke"}`))
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, form.Close())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/report/issue/decompress", &body)
	req.Header.Set(echo.HeaderContentType, form.FormDataContentType())
	rec := httptest.NewRecorder()
	h := &Handler{}
	require.NoError(t, h.HandleDecompressIssueReport(echo.New().NewContext(req, rec)))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "it broke")
}

func TestDecodeIssueReportLimitsSize(t *testing.T) {
	document := `{"description":"` + strings.Repeat("a", 2<<20) + `"}`

	report, err := decodeIssueReport(io.NopCloser(strings.NewReader(document)), int64(len(document)))
	require.NoError(t, err)
	require.Len(t, report.Description, 2<<20)

	_, err = decodeIssueReport(io.NopCloser(strings.NewReader(document)), 1<<20)
	require.ErrorContains(t, err, "exceeds 1 MiB")
	require.Equal(t, http.StatusRequestEntityTooLarge, statusCodeForError(err))
}
