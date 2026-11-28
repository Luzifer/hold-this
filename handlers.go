package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gofrs/uuid"
	"github.com/sirupsen/logrus"
)

const dirCreateMode = 0o750

func deriveFile(r *http.Request) (string, error) {
	absRoot, err := filepath.Abs(cfg.RootDir)
	if err != nil {
		return "", fmt.Errorf("getting absolute root: %w", err)
	}

	file := filepath.Clean(path.Join(absRoot, strings.TrimLeft(r.URL.Path, "/")))
	if !strings.HasPrefix(file, path.Join(absRoot, "")) {
		return "", errors.New("break-out attempt")
	}

	return file, nil
}

func genericHTTPError(w http.ResponseWriter, reqID string, err error, desc string) {
	logrus.WithField("req_id", reqID).WithError(err).Error(desc)
	http.Error(w, fmt.Sprintf("something went wrong: %s", reqID), http.StatusInternalServerError)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	reqID := uuid.Must(uuid.NewV4()).String()

	f, err := deriveFile(r)
	if err != nil {
		genericHTTPError(w, reqID, err, "deriving file for request")
		return
	}

	stat, err := os.Stat(f)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		genericHTTPError(w, reqID, err, "stating file")
		return
	}

	if stat.IsDir() {
		genericHTTPError(w, reqID, errors.New("is directory"), "refusing to delete dir")
		return
	}

	if err = os.Remove(f); err != nil {
		genericHTTPError(w, reqID, err, "deleting file")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	reqID := uuid.Must(uuid.NewV4()).String()

	f, err := deriveFile(r)
	if err != nil {
		genericHTTPError(w, reqID, err, "deriving file for request")
		return
	}

	stat, err := os.Stat(f)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		genericHTTPError(w, reqID, err, "stating file")
		return
	}

	if stat.IsDir() {
		genericHTTPError(w, reqID, errors.New("is directory"), "refusing to get dir")
		return
	}

	http.ServeFile(w, r, f)
}

func handlePut(w http.ResponseWriter, r *http.Request) {
	reqID := uuid.Must(uuid.NewV4()).String()

	f, err := deriveFile(r)
	if err != nil {
		genericHTTPError(w, reqID, err, "deriving file for request")
		return
	}

	if err = os.MkdirAll(path.Dir(f), dirCreateMode); err != nil {
		genericHTTPError(w, reqID, err, "ensuring directory for file")
		return
	}

	out, err := os.CreateTemp(path.Dir(f), ".upload-*")
	if err != nil {
		genericHTTPError(w, reqID, err, "creating temporary file")
		return
	}
	defer func() {
		if err := os.Remove(out.Name()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			logrus.WithField("req_id", reqID).WithError(err).Error("removing temporary file")
		}
	}()

	_, copyErr := io.Copy(out, r.Body)
	closeErr := out.Close()
	if err = errors.Join(copyErr, closeErr); err != nil {
		genericHTTPError(w, reqID, err, "writing temp file")
		return
	}

	if err = os.Rename(out.Name(), f); err != nil {
		genericHTTPError(w, reqID, err, "replacing file")
		return
	}

	w.WriteHeader(http.StatusCreated)
}
