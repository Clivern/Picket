// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package recorder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"
)

// BridgeConfig describes a local camera to publish as RTSP.
type BridgeConfig struct {
	// Source is "usb" (ffmpeg with v4l2) or "csi" (Raspberry Pi Camera Module with rpicam-vid).
	Source string
	// Device is the video device for the usb source, e.g. /dev/video0.
	Device string
	// To is the RTSP URL to publish to, e.g. rtsp://127.0.0.1:8554/front.
	To     string
	Width  int
	Height int
	FPS    int
}

const bridgeRestartDelay = 3 * time.Second

// Bridge publishes a local camera as RTSP until ctx is cancelled.
func Bridge(ctx context.Context, cfg BridgeConfig) error {
	if cfg.Source != "usb" && cfg.Source != "csi" {
		return fmt.Errorf("unknown source %q, use usb or csi", cfg.Source)
	}
	if cfg.To == "" {
		return errors.New("rtsp target is required")
	}

	log.Info().Str("source", cfg.Source).Str("to", cfg.To).Msg("Publishing camera")

	for {
		started := time.Now()
		err := runBridgePipeline(ctx, cfg)
		if ctx.Err() != nil {
			log.Info().Msg("Camera bridge stopped")
			return nil
		}
		log.Error().Err(err).Msg("Camera pipeline exited, restarting")

		// A run that lasted a while resets the wait, so a stable camera restarts quickly.
		wait := bridgeRestartDelay
		if time.Since(started) > time.Minute {
			wait = 0
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}

// runBridgePipeline starts the capture and publish processes and returns when one of them exits.
func runBridgePipeline(ctx context.Context, cfg BridgeConfig) error {
	size := strconv.Itoa(cfg.Width) + "x" + strconv.Itoa(cfg.Height)
	fps := strconv.Itoa(cfg.FPS)

	if cfg.Source == "usb" {
		ff := exec.CommandContext(ctx, "ffmpeg",
			"-hide_banner", "-loglevel", "warning",
			"-f", "v4l2", "-video_size", size, "-framerate", fps, "-i", cfg.Device,
			"-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-pix_fmt", "yuv420p",
			"-g", fps,
			"-f", "rtsp", "-rtsp_transport", "tcp", cfg.To,
		)
		ff.Stdout, ff.Stderr = os.Stdout, os.Stderr
		return ff.Run()
	}

	// csi: rpicam-vid writes H.264 to stdout, and ffmpeg copies it into RTSP without re-encoding.
	cam := exec.CommandContext(ctx, "rpicam-vid",
		"-t", "0", "--nopreview", "--inline",
		"--width", strconv.Itoa(cfg.Width), "--height", strconv.Itoa(cfg.Height),
		"--framerate", fps, "--codec", "h264", "-o", "-",
	)
	cam.Stderr = os.Stderr

	pipe, err := cam.StdoutPipe()
	if err != nil {
		return fmt.Errorf("pipe camera output: %w", err)
	}

	ff := exec.CommandContext(ctx, "ffmpeg",
		"-hide_banner", "-loglevel", "warning",
		"-f", "h264", "-i", "pipe:0",
		"-c:v", "copy",
		"-f", "rtsp", "-rtsp_transport", "tcp", cfg.To,
	)
	ff.Stdin = pipe
	ff.Stdout, ff.Stderr = os.Stdout, os.Stderr

	if err := cam.Start(); err != nil {
		return fmt.Errorf("start rpicam-vid: %w", err)
	}
	if err := ff.Start(); err != nil {
		_ = cam.Process.Kill()
		_ = cam.Wait()
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	// The first process to exit ends the run, and the other one is stopped.
	errs := make(chan error, 2)
	go func() { errs <- cam.Wait() }()
	go func() { errs <- ff.Wait() }()
	first := <-errs
	_ = cam.Process.Kill()
	_ = ff.Process.Kill()
	<-errs

	if first == nil {
		first = io.EOF
	}
	return first
}
