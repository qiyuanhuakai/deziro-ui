package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
)

func main() {
	location, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	root := filepath.Dir(location)
	if err := os.Setenv("WEBVIEW2_USER_DATA_FOLDER", filepath.Join(root, "webview2-profile")); err != nil {
		log.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "url.txt"), []byte("http://"+listener.Addr().String()), 0600)
	var mutex sync.Mutex
	mode := "light"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mode", func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		fmt.Fprint(w, mode)
	})
	mux.HandleFunc("POST /mode", func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		mode = "dark"
		fmt.Fprint(w, mode)
	})
	mux.HandleFunc("POST /event", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		fmt.Println(string(body))
	})
	mux.Handle("/", http.FileServer(http.Dir(filepath.Join(root, "dist"))))
	go http.Serve(listener, mux)
	mygo.App.SetName("Deziro WebView2 IME probe")
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Deziro v0.6.1 WebView2 IME Acceptance",
			Width: 530, Height: 620, URL: "http://" + listener.Addr().String()})
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
