package main

import (
	"crypto/rand"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"regexp"
	"strings"
	"syscall"
)

//go:embed "public"
var files embed.FS

const maxSessionSize = 128 * 1024

func defaultEnv(envName, defaultVal string) string {
	val := os.Getenv(envName)
	if val == "" {
		return defaultVal
	}
	return val
}

var (
	listenAddr           = defaultEnv("TEAMWHEEL_LISTENADDR", ":7079")
	dataDir              = defaultEnv("TEAMWHEEL_DATADIR", "./data")
	maxDataDirSizeString = defaultEnv("TEAMWHEEL_DATADIR_SIZE", "20MB")

	logger = slog.Default()
)

func main() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)

	errs := make(chan error, 1)
	handleErr := func(err error) {
		logger.Error("encountered error", "err", err)
		errs <- err
	}

	go func() {
		mux := http.NewServeMux()
		publicFiles, err := fs.Sub(files, "public")
		if err != nil {
			handleErr(err)
			return
		}
		httpFileServer := http.FileServerFS(publicFiles)
		mux.HandleFunc("GET /", createSessionID)
		mux.Handle("GET /w/", stripWheelPrefix(`^/w/[\d\w]+/`, httpFileServer.ServeHTTP))
		mux.HandleFunc("GET /api/wheels/{sessionID}", getSession)
		mux.HandleFunc("PUT /api/wheels/{sessionID}", writeSession)

		server := &http.Server{
			Handler: mux,
			Addr:    listenAddr,
		}
		logger.Info("Listening", "addr", listenAddr)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			logger.Error("http server failed", "err", err)
		}
	}()
	select {
	case <-sigs:
		os.Exit(0)
	case err := <-errs:
		logger.Error("Aborting with error", "err", err)
		os.Exit(1)
	}
}

func stripWheelPrefix(prefixPattern string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		patternReg := regexp.MustCompile(prefixPattern)
		if !patternReg.MatchString(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		matches := patternReg.FindAllString(r.URL.Path, 1)
		newPath := strings.TrimPrefix(r.URL.Path, matches[0])
		r.URL.Path = newPath
		r.URL.RawPath = newPath
		next(w, r)
	}
}

func createSessionID(w http.ResponseWriter, r *http.Request) {
	sessionID := randomID()
	http.Redirect(w, r, fmt.Sprintf("/w/%s/", sessionID), http.StatusTemporaryRedirect)
}

func writeSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")
	sessionPath := path.Join(dataDir, sessionID)
	sessionFile, err := os.OpenFile(sessionPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(0644))
	if err != nil {
		logger.Error("failed to open session file for writing", "filePath", sessionPath, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer sessionFile.Close()
	bodyReader := io.LimitReader(r.Body, maxSessionSize)
	_, err = io.Copy(sessionFile, bodyReader)
	if err != nil {
		logger.Error("failed to store session", "filePath", sessionPath, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func getSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")
	sessionPath := path.Join(dataDir, sessionID)
	sessionFile, err := os.Open(sessionPath)
	if err != nil {
		logger.Error("failed to open session file", "filePath", sessionPath, "err", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer sessionFile.Close()
	sessionReader := io.LimitReader(sessionFile, maxSessionSize)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = io.Copy(w, sessionReader)
	if err != nil {
		logger.Error("failed to write session to connection", "filePath", sessionPath, "err", err)
	}
}

func randomID() string {
	idLen := 22
	const letterBytes = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	bytes := make([]byte, idLen)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}
	for i, b := range bytes {
		bytes[i] = letterBytes[b%byte(len(letterBytes))]
	}
	return string(bytes)
}
