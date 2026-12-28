package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/drTragger/mykola-miniapp/internal/power"
	"github.com/drTragger/mykola-miniapp/internal/processes"
	"github.com/drTragger/mykola-miniapp/internal/qbittorrent"
)

// powerDelay lets the HTTP response reach the client before the host goes down.
var powerDelay = 2 * time.Second

func powerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	action, ok := power.Parse(req.Action)
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown action")
		return
	}
	log.Printf("power action requested: %s (%s)", action, clientIP(r))
	power.Schedule(action, powerDelay)
	writeOK(w)
}

func listProcesses(svc *processes.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		items, total, err := svc.List(processes.ListParams{
			Search: q.Get("search"), Sort: q.Get("sort"), Dir: q.Get("dir"),
			Limit: queryInt(r, "limit"), Offset: queryInt(r, "offset"),
		})
		if err != nil {
			serverError(w, "processes", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
	}
}

func signalProcess(svc *processes.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pid, err := strconv.ParseInt(r.PathValue("pid"), 10, 32)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid pid")
			return
		}
		var req struct {
			Action string `json:"action"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		err = svc.Signal(int32(pid), req.Action)
		log.Printf("process %d: %q requested by %s: %v", pid, req.Action, clientIP(r), err)
		switch {
		case err == nil:
			writeOK(w)
		case errors.Is(err, processes.ErrNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, processes.ErrUnknownAction):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusConflict, err.Error())
		}
	}
}

// TorrentClient is the part of qBittorrent the page uses.
type TorrentClient interface {
	ListTorrents(ctx context.Context) ([]qbittorrent.Torrent, error)
	Peers(ctx context.Context, hash string) ([]qbittorrent.Peer, error)
	Pause(ctx context.Context, hashes []string) error
	Resume(ctx context.Context, hashes []string) error
	Delete(ctx context.Context, hashes []string, deleteFiles bool) error
}

// torrentHash also keeps out "all", which qBittorrent would apply to every torrent.
var torrentHash = regexp.MustCompile(`^[0-9a-fA-F]{40}([0-9a-fA-F]{24})?$`)

func listTorrents(client TorrentClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		torrents, err := client.ListTorrents(r.Context())
		if err != nil {
			torrentError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"torrents": torrents})
	}
}

func listPeers(client TorrentClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hash := r.PathValue("hash")
		if !torrentHash.MatchString(hash) {
			writeError(w, http.StatusBadRequest, "invalid hash")
			return
		}
		peers, err := client.Peers(r.Context(), hash)
		if err != nil {
			torrentError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"peers": peers})
	}
}

type torrentsRequest struct {
	Hashes      []string `json:"hashes"`
	DeleteFiles bool     `json:"deleteFiles"`
}

func torrentsAction(action func(context.Context, torrentsRequest) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req torrentsRequest
		if !readJSON(w, r, &req) {
			return
		}
		if len(req.Hashes) == 0 {
			writeError(w, http.StatusBadRequest, "hashes are required")
			return
		}
		for _, hash := range req.Hashes {
			if !torrentHash.MatchString(hash) {
				writeError(w, http.StatusBadRequest, "invalid hash")
				return
			}
		}
		if err := action(r.Context(), req); err != nil {
			torrentError(w, err)
			return
		}
		writeOK(w)
	}
}

func torrentError(w http.ResponseWriter, err error) {
	log.Print(err)
	writeError(w, http.StatusBadGateway, "qBittorrent не відповідає або відхилив запит")
}
