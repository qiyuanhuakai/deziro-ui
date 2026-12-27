// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"log"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Exercise the same OS window and view that an interactive launch uses.
// A tester screenshot alone cannot tell if the compositor showed a window.
func showOnce(options mygo.WindowOptions, build func()) error {
	var presented atomic.Bool
	timeout := time.AfterFunc(45*time.Second, func() { log.Fatal("timed out waiting for visible Explorer frame") })
	defer timeout.Stop()
	mygo.App.WhenReady(func() {
		frames := make(chan string, 1)
		options.Content = ui.View(func() {
			build()
			size := ui.Current().Size()
			ui.AfterFrame(func() {
				v := size.Get()
				if v.Width > 0 && v.Height > 0 {
					select {
					case frames <- fmt.Sprintf("%dx%d", v.Width, v.Height):
					default:
					}
				}
			})
		})
		window := mygo.NewWindow(options)
		go func() {
			size := <-frames
			for !window.IsVisible() {
				time.Sleep(30 * time.Millisecond)
			}
			fmt.Printf("Explorer visible after frame: %s %s %s\n", runtime.GOOS, runtime.GOARCH, size)
			presented.Store(true)
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	if !presented.Load() {
		return fmt.Errorf("Explorer closed before it presented a visible frame")
	}
	return nil
}
