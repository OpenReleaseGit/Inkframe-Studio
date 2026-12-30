//go:build linux

// Inkframe Studio desktop shell for Linux. Starts the local studio service with Node and shows the UI in a
// GTK 4 window (WebKitGTK 6). The Windows-only parts (Windows PIN and password checks, the in-app updater,
// the sign-in window) are left out: sign-in opens in the user's own browser.
package main

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <gtk/gtk.h>
#include <webkit/webkit.h>

static GMainLoop *ink_loop;
static WebKitWebView *ink_view;

static gboolean ink_close(GtkWindow *w, gpointer data) {
	g_main_loop_quit(ink_loop);
	return FALSE; // let GTK destroy the window
}

static gboolean ink_load_idle(gpointer data) {
	char *url = (char *)data;
	webkit_web_view_load_uri(ink_view, url);
	free(url);
	return G_SOURCE_REMOVE;
}

// Logs the page title once the UI has loaded, so a start can be checked from the log.
static void ink_loaded(WebKitWebView *v, WebKitLoadEvent ev, gpointer data) {
	if (ev != WEBKIT_LOAD_FINISHED) return;
	const char *title = webkit_web_view_get_title(v);
	fprintf(stderr, "Inkframe Studio: page loaded: %s\n", title ? title : "(no title)");
}

// Safe to call from any thread: the page loads on the GTK thread.
static void ink_load(const char *url) {
	g_idle_add(ink_load_idle, strdup(url));
}

// Blocks until the window is closed. Must run on the main OS thread.
static void ink_run(const char *title, int width, int height) {
	gtk_init();
	// Registering the application ID lets a sandboxed WebKit process name its accessibility connection.
	GtkApplication *app = gtk_application_new("io.github.OpenReleaseGit.InkframeStudio", G_APPLICATION_NON_UNIQUE);
	g_application_register(G_APPLICATION(app), NULL, NULL);
	ink_loop = g_main_loop_new(NULL, FALSE);
	GtkWidget *win = gtk_window_new();
	gtk_window_set_title(GTK_WINDOW(win), title);
	gtk_window_set_default_size(GTK_WINDOW(win), width, height);
	ink_view = WEBKIT_WEB_VIEW(webkit_web_view_new());
	gtk_window_set_child(GTK_WINDOW(win), GTK_WIDGET(ink_view));
	g_signal_connect(win, "close-request", G_CALLBACK(ink_close), NULL);
	g_signal_connect(ink_view, "load-changed", G_CALLBACK(ink_loaded), NULL);
	webkit_web_view_load_html(ink_view, "<body style='background:#171a1b'></body>", NULL);
	gtk_window_present(GTK_WINDOW(win));
	g_main_loop_run(ink_loop);
}
*/
import "C"

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

func init() {
	// GTK has to run on the process's main thread.
	runtime.LockOSThread()
}

func main() {
	exe, _ := os.Executable()
	bin := filepath.Dir(exe)
	app, err := findApp(bin)
	if err != nil {
		fail(err)
	}
	// Inside an AppImage the Node runtime and the WebKit helper processes sit next to this binary.
	node := os.Getenv("INKFRAME_NODE")
	if node == "" {
		node = "node"
		if _, err := os.Stat(filepath.Join(bin, "node")); err == nil {
			node = filepath.Join(bin, "node")
		}
	}
	if os.Getenv("WEBKIT_EXEC_PATH") == "" {
		if _, err := os.Stat(filepath.Join(bin, "WebKitWebProcess")); err == nil {
			os.Setenv("WEBKIT_EXEC_PATH", bin)
		}
	}

	cmd := exec.Command(node, "--disable-warning=ExperimentalWarning", "server/index.mjs")
	cmd.Dir = app
	cmd.Env = append(os.Environ(), "INKFRAME_DESKTOP=1")
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		fail(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fail(err)
	}
	if err := cmd.Start(); err != nil {
		fail(fmt.Errorf("could not start Node (%s): %w", node, err))
	}

	// The service prints INKFRAME_URL once it is listening. Keep reading so it never blocks on a full pipe.
	ready := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			if u, ok := strings.CutPrefix(line, "INKFRAME_URL "); ok {
				ready <- u
				continue
			}
			fmt.Fprintln(os.Stderr, line)
		}
	}()
	go func() {
		u := <-ready
		cs := C.CString(u)
		defer C.free(unsafe.Pointer(cs))
		C.ink_load(cs)
	}()

	title := C.CString("Inkframe Studio")
	defer C.free(unsafe.Pointer(title))
	C.ink_run(title, 1280, 800)

	// Closing stdin asks the service to stop; it gets a few seconds before it is killed.
	stdin.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(8 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}

// findApp looks for the folder that holds server/index.mjs: INKFRAME_APP, then the AppImage layout
// (share/inkframe next to bin/), then app/ next to the binary, then the repo root for go run from desktop/.
func findApp(bin string) (string, error) {
	cands := []string{os.Getenv("INKFRAME_APP"), filepath.Join(bin, "..", "share", "inkframe"), filepath.Join(bin, "app"), "..", "."}
	for _, c := range cands {
		if c == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(c, "server", "index.mjs")); err == nil {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("could not find the app (server/index.mjs); set INKFRAME_APP")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "Inkframe Studio:", err)
	os.Exit(1)
}
