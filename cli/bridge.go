// Copyright 2025 Clivern. All rights reserved.
// Use of this source code is governed by the MIT
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/clivern/picket/pkg/recorder"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var bridgeOpts recorder.BridgeConfig

var bridgeCmd = &cobra.Command{
	Use:   "bridge",
	Short: "Publish a local camera to an RTSP server so Picket can read it",
	Long: `Read a camera attached to this machine and publish it as RTSP.

  --source usb   USB webcam through ffmpeg (v4l2), e.g. /dev/video0
  --source csi   Raspberry Pi Camera Module through rpicam-vid

The RTSP server (for example mediamtx) must already be running at --to.
The pipeline restarts if it stops, until this command is interrupted.`,
	Example: `  picket bridge --source usb --device /dev/video0 --to rtsp://127.0.0.1:8554/front
  picket bridge --source csi --to rtsp://127.0.0.1:8554/porch`,
	Run: func(_ *cobra.Command, _ []string) {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		if err := recorder.Bridge(ctx, bridgeOpts); err != nil {
			log.Fatal().Err(err).Msg("Camera bridge failed")
		}
	},
}

func init() {
	bridgeCmd.Flags().StringVar(&bridgeOpts.Source, "source", "usb", "camera type: usb or csi")
	bridgeCmd.Flags().StringVar(&bridgeOpts.Device, "device", "/dev/video0", "video device for --source usb")
	bridgeCmd.Flags().StringVar(&bridgeOpts.To, "to", "", "RTSP URL to publish to, e.g. rtsp://127.0.0.1:8554/front")
	bridgeCmd.Flags().IntVar(&bridgeOpts.Width, "width", 1280, "frame width")
	bridgeCmd.Flags().IntVar(&bridgeOpts.Height, "height", 720, "frame height")
	bridgeCmd.Flags().IntVar(&bridgeOpts.FPS, "fps", 15, "frames per second")
	_ = bridgeCmd.MarkFlagRequired("to")

	rootCmd.AddCommand(bridgeCmd)
}
