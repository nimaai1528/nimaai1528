// tsf: tiny Tailscale Funnel front for nima-vps (tsnet, no root, no tailscaled/localapi)
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tailscale.com/tsnet"
)

func proxy(target string) http.Handler {
	u, err := url.Parse(target)
	if err != nil {
		log.Fatal(err)
	}
	return httputil.NewSingleHostReverseProxy(u)
}

func main() {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "tsf", "state")
	os.MkdirAll(dir, 0700)
	host := os.Getenv("TSF_HOSTNAME")
	if host == "" {
		host = "nima-vps"
	}
	srv := &tsnet.Server{
		Hostname: host,
		Dir:      dir,
		Logf:     func(string, ...any) {},
		UserLogf: log.Printf,
	}
	defer srv.Close()
	if _, err := srv.Up(nil); err != nil {
		log.Fatalf("up: %v", err)
	}
	mux := http.NewServeMux()
	vless := os.Getenv("TSF_NIMA")
	if vless == "" {
		vless = "http://127.0.0.1:10000"
	}
	mux.Handle("/nima", proxy(vless))
	mux.Handle("/nima/", proxy(vless))
	root := os.Getenv("TSF_ROOT") // e.g. http://127.0.0.1:8080 for a future site
	if root != "" {
		mux.Handle("/", proxy(root))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "nima-vps ok\n")
		})
	}
	for {
		ln, err := srv.ListenFunnel("tcp", ":443")
		if err != nil {
			log.Printf("funnel not ready: %v (retrying in 30s)", err)
			time.Sleep(30 * time.Second)
			continue
		}
		doms := srv.CertDomains()
		log.Printf("FUNNEL READY: https://%s/", strings.Join(doms, " "))
		fmt.Println("FUNNEL READY")
		log.Fatal(http.Serve(ln, mux))
	}
}
