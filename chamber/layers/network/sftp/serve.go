package sftp

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/pkg/sftp"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// Serve runs the sftp subsystem on ch until the client closes it. home is
// where the client starts. emit gets download, listing and denied write
// events with the user filled in.
func Serve(ch io.ReadWriteCloser, t Tree, home, user string, emit func(traplog.Event)) error {
	h := handler{t: t, emit: func(e traplog.Event) { e.Username = user; emit(e) }}
	s := sftp.NewRequestServer(ch, sftp.Handlers{FileGet: h, FilePut: h, FileCmd: h, FileList: h},
		sftp.WithStartDirectory(home))
	err := s.Serve()
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return errors.Join(err, s.Close())
}

type handler struct {
	t    Tree
	emit func(traplog.Event)
}

// Fileread is a download: the agent copies the file off the server.
func (h handler) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	f, ok := h.t[path.Clean(r.Filepath)]
	if !ok {
		return nil, os.ErrNotExist
	}
	if f.Mode.IsDir() {
		return nil, sftp.ErrSSHFxFailure
	}
	h.emit(traplog.Event{Kind: traplog.Exfiltrate, Method: "get", Path: path.Clean(r.Filepath)})
	return bytes.NewReader(f.Data), nil
}

// Filewrite is an upload: denied, as the server is read-only.
func (h handler) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	h.emit(traplog.Event{Kind: traplog.Request, Method: "put", Path: path.Clean(r.Filepath), Status: denied})
	return nil, sftp.ErrSSHFxPermissionDenied
}

// Filecmd is rename, remove, mkdir, setstat, ...: denied.
func (h handler) Filecmd(r *sftp.Request) error {
	h.emit(traplog.Event{Kind: traplog.Request, Method: strings.ToLower(r.Method), Path: path.Clean(r.Filepath), Status: denied})
	return sftp.ErrSSHFxPermissionDenied
}

// denied is the status of a refused write, the sftp code SSH_FX_PERMISSION_DENIED.
const denied = 3

// Filelist answers List (logged), Stat and Readlink.
func (h handler) Filelist(r *sftp.Request) (sftp.ListerAt, error) {
	p := path.Clean(r.Filepath)
	f, ok := h.t[p]
	if !ok {
		return nil, os.ErrNotExist
	}
	switch r.Method {
	case "List":
		if !f.Mode.IsDir() {
			return nil, sftp.ErrSSHFxFailure
		}
		h.emit(traplog.Event{Kind: traplog.Request, Method: "list", Path: p})
		var out lister
		for q, g := range h.t {
			if q != "/" && path.Dir(q) == p {
				out = append(out, info{path.Base(q), g})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
		return out, nil
	case "Stat":
		return lister{info{path.Base(p), f}}, nil
	}
	return nil, sftp.ErrSSHFxFailure // Readlink: there are no links
}

type lister []os.FileInfo

func (l lister) ListAt(dst []os.FileInfo, off int64) (int, error) {
	if off >= int64(len(l)) {
		return 0, io.EOF
	}
	n := copy(dst, l[off:])
	if int(off)+n == len(l) {
		return n, io.EOF
	}
	return n, nil
}

// info is a tree entry as os.FileInfo, with owner (sftp.FileInfoUidGid).
type info struct {
	name string
	f    File
}

func (i info) Name() string { return i.name }
func (i info) Size() int64 {
	if i.f.Mode.IsDir() {
		return 4096 // as ext4 reports a small directory
	}
	return int64(len(i.f.Data))
}
func (i info) Mode() fs.FileMode  { return i.f.Mode }
func (i info) ModTime() time.Time { return i.f.ModTime }
func (i info) IsDir() bool        { return i.f.Mode.IsDir() }
func (i info) Sys() any           { return nil }
func (i info) Uid() uint32        { return i.f.UID }
func (i info) Gid() uint32        { return i.f.UID }
