// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package recorder

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"
)

// restartDelay is how long a stream waits before restarting ffmpeg after it exits.
const restartDelay = 5 * time.Second

// pidFile records the ffmpeg process of a camera so a leftover one can be stopped on restart.
const pidFile = "ffmpeg.pid"

// stream is one running ffmpeg process for a camera.
type stream struct {
	cancel  context.CancelFunc
	running atomic.Bool
}

// Recorder runs one ffmpeg process per camera, writing a live HLS playlist and MP4 segments.
type Recorder struct {
	root    string
	mu      sync.Mutex
	streams map[string]*stream
}

// New returns a recorder that writes camera output under root.
func New(root string) *Recorder {
	return &Recorder{
		root:    root,
		streams: make(map[string]*stream),
	}
}

// Start streams a camera for live view, and saves it when record is true.
func (r *Recorder) Start(cameraId, rtspURL string, record bool) error {
	r.Stop(cameraId)

	dir := r.CameraDir(cameraId)
	err := os.MkdirAll(filepath.Join(dir, "live"), 0o755)
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Join(dir, "recordings"), 0o755)
	if err != nil {
		return err
	}

	killStale(dir)

	ctx, cancel := context.WithCancel(context.Background())
	s := &stream{cancel: cancel}

	r.mu.Lock()
	r.streams[cameraId] = s
	r.mu.Unlock()

	go r.run(ctx, s, cameraId, rtspURL, dir, record)

	return nil
}

// Stop stops recording a camera. Recorded footage on disk is kept.
func (r *Recorder) Stop(cameraId string) {
	r.mu.Lock()
	s, ok := r.streams[cameraId]
	delete(r.streams, cameraId)
	r.mu.Unlock()

	if ok {
		s.cancel()
	}
}

// StopAll stops every camera.
func (r *Recorder) StopAll() {
	r.mu.Lock()
	ids := make([]string, 0, len(r.streams))
	for id := range r.streams {
		ids = append(ids, id)
	}
	r.mu.Unlock()

	for _, id := range ids {
		r.Stop(id)
	}
}

// IsRunning reports whether the camera's ffmpeg process is currently up.
func (r *Recorder) IsRunning(cameraId string) bool {
	r.mu.Lock()
	s, ok := r.streams[cameraId]
	r.mu.Unlock()

	return ok && s.running.Load()
}

// CameraDir is the folder holding one camera's live playlist and recordings.
func (r *Recorder) CameraDir(cameraId string) string {
	return filepath.Join(r.root, cameraId)
}

// run keeps ffmpeg running for one camera until ctx is cancelled, restarting it after failures.
func (r *Recorder) run(ctx context.Context, s *stream, cameraId, rtspURL, dir string, record bool) {
	for {
		cmd := exec.CommandContext(ctx, "ffmpeg", ffmpegArgs(rtspURL, dir, record)...)

		err := cmd.Start()
		if err == nil {
			s.running.Store(true)
			writePID(dir, cmd.Process.Pid)
			err = cmd.Wait()
			s.running.Store(false)
		}

		if ctx.Err() != nil {
			return
		}

		log.Error().
			Err(err).
			Str("cameraId", cameraId).
			Msg("Camera stream stopped, restarting")

		select {
		case <-ctx.Done():
			return
		case <-time.After(restartDelay):
		}
	}
}

// killStale stops an ffmpeg process left running by an earlier server for the same camera folder.
func killStale(dir string) {
	data, err := os.ReadFile(filepath.Join(dir, pidFile))
	if err != nil {
		return
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return
	}

	out, err := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return
	}

	if strings.Contains(string(out), dir) {
		if proc, err := os.FindProcess(pid); err == nil {
			_ = proc.Kill()
		}
	}
}

// writePID records the ffmpeg process id for a camera folder.
func writePID(dir string, pid int) {
	_ = os.WriteFile(filepath.Join(dir, pidFile), []byte(strconv.Itoa(pid)), 0o644)
}

// ffmpegArgs builds one ffmpeg command: stream copy from RTSP into an HLS live playlist and MP4 segments.
func ffmpegArgs(rtspURL, dir string, record bool) []string {
	args := []string{
		"-hide_banner", "-loglevel", "warning",
		"-rtsp_transport", "tcp",
		"-i", rtspURL,
		"-map", "0:v:0", "-c:v", "copy", "-an",
		"-f", "hls",
		"-hls_time", "2",
		"-hls_list_size", "6",
		"-hls_flags", "delete_segments+independent_segments+omit_endlist",
		"-hls_segment_filename", filepath.Join(dir, "live", "seg%05d.ts"),
		filepath.Join(dir, "live", "index.m3u8"),
	}

	if record {
		args = append(args,
			"-map", "0:v:0", "-c:v", "copy", "-an",
			"-f", "segment",
			"-segment_format", "mp4",
			"-segment_format_options", "movflags=+frag_keyframe+empty_moov+default_base_moof",
			"-segment_time", "600",
			"-reset_timestamps", "1",
			"-strftime", "1",
			filepath.Join(dir, "recordings", "%Y%m%d-%H%M%S.mp4"),
		)
	}

	return args
}
