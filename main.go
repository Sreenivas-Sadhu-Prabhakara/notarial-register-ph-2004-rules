// Command notarial-register-ph-2004-rules keeps the chronological notarial
// register that a Philippine notary public is required to keep under Rule VI
// of the 2004 Rules on Notarial Practice (A.M. No. 02-8-13-SC): every field
// the rule asks for, printable register pages, the weekly certification, and
// the monthly return of certified copies to the Clerk of Court.
//
// It is a RECORD-KEEPING AID for the notary's own register and nothing more.
// It is not legal advice, it is not a filing service, it submits nothing to
// any court, and it does not replace the permanently bound book that Rule VI,
// Section 1(b) requires. The notary remains responsible for keeping,
// maintaining, protecting and producing that register.
//
// It is one binary with no dependencies outside the Go standard library. It
// serves a small web interface on the loopback address and stores everything
// in a plain JSON file on the same machine. It makes NO outbound network
// connection of any kind: no telemetry, no update check, no link to any court
// system. Nothing recorded here leaves the machine it is recorded on.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed web
var webFiles embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on; loopback only unless you deliberately change it")
	data := flag.String("data", "./notarial-register-ph-2004-rules-data.json", "path to the local data file holding the register")
	backups := flag.Int("backups", 5, "how many numbered copies of the previous data file to keep beside it")
	flag.Parse()

	if err := run(*addr, *data, *backups); err != nil {
		log.Fatalf("notarial-register-ph-2004-rules: %v", err)
	}
}

func run(addr, data string, backups int) error {
	store, err := OpenStore(data, backups)
	if err != nil {
		return err
	}

	ui, err := fs.Sub(webFiles, "web")
	if err != nil {
		return fmt.Errorf("could not open the embedded interface: %w", err)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("could not listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           NewServer(store, ui),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	out := log.New(os.Stdout, "", 0)
	out.Printf("Notarial register — 2004 Rules on Notarial Practice (Philippines)")
	out.Printf("  open      http://%s", listener.Addr().String())
	out.Printf("  register  %s", store.Path())
	out.Printf("  backups   %d previous copies kept beside it", backups)
	out.Printf("  offline   nothing is sent anywhere; entries are append-only; stop with Ctrl-C")

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
