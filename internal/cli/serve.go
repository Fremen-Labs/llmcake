package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"llmcake/internal/httpapi"
)

func serve(ctx context.Context, opt Options, p parsed) int {
	home, err := opt.homeDir(p)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	eng, err := opt.load(home)
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 4
	}
	host, port, err := ParseBind(opt.LookupEnv("LLMCAKE_BIND"))
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: %s\n", err)
		return 3
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		fmt.Fprintf(opt.Stderr, "llmcake: serve: %s\n", err)
		return 3
	}
	tcp, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		if cerr := ln.Close(); cerr != nil {
			fmt.Fprintf(opt.Stderr, "llmcake: serve: close: %s\n", cerr)
		}
		fmt.Fprint(opt.Stderr, "llmcake: serve: unexpected listen address\n")
		return 3
	}
	web := p.web
	if !p.webSet {
		web = "web/dist"
	}
	fmt.Fprintf(opt.Stderr, "listening %s\n", net.JoinHostPort(host, strconv.Itoa(tcp.Port)))
	srv := httpapi.New(eng, web, opt.Stderr).HTTPServer()
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shut, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if serr := srv.Shutdown(shut); serr != nil {
			fmt.Fprintf(opt.Stderr, "llmcake: serve: %s\n", serr)
			return 3
		}
		<-errCh
		return 0
	case err := <-errCh:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return 0
		}
		fmt.Fprintf(opt.Stderr, "llmcake: serve: %s\n", err)
		return 3
	}
}
