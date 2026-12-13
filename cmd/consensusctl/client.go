package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// The client commands put, get, status and evidence list (task client-api,
// A-08). Each sends one request to one node. A success answer: its JSON body on
// stdout, exit 0. An error answer: one stderr line "<status> <title>: <detail>",
// exit 1. A connection error or a timeout: exit 1. A usage error: exit 2 and no
// request.

const (
	defaultAddr   = "127.0.0.1:27000" // node 0 of the default genesis
	clientTimeout = 10 * time.Second
	maxAnswer     = 16 << 20
)

// newHTTPClient makes a client that does not follow redirects.
func newHTTPClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = 8
	return &http.Client{
		Timeout:   clientTimeout,
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// call sends one request to addr and gives the status code and the body.
func call(hc *http.Client, method, addr, path string, body []byte) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, "http://"+addr+path, rd)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, data, nil
}

// problemLine makes the stderr line of an error answer.
func problemLine(code int, data []byte) string {
	var p struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	if json.Unmarshal(data, &p) != nil || p.Title == "" {
		p.Title, p.Detail = http.StatusText(code), "unexpected answer"
	}
	return fmt.Sprintf("%d %s: %s", code, p.Title, p.Detail)
}

// clientCmd runs one of "put", "get", "status", "evidence list".
func clientCmd(cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", defaultAddr, "node HTTP address")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	want := map[string]int{"put": 2, "get": 1, "status": 0, "evidence list": 0}[cmd]
	if fs.NArg() != want {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var method, path string
	var body []byte
	switch cmd {
	case "put":
		k, v := fs.Arg(0), fs.Arg(1)
		if !utf8.ValidString(k) || !utf8.ValidString(v) { // json.Marshal would change them (A-01)
			fmt.Fprintln(stderr, usage)
			return 2
		}
		body, _ = json.Marshal(struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}{k, v})
		method, path = http.MethodPost, "/tx"
	case "get":
		method, path = http.MethodGet, "/kv/"+url.PathEscape(fs.Arg(0))
	case "status":
		method, path = http.MethodGet, "/status"
	default:
		method, path = http.MethodGet, "/evidence"
	}
	hc := newHTTPClient()
	defer hc.CloseIdleConnections()
	code, data, err := call(hc, method, *addr, path, body)
	if err != nil {
		fmt.Fprintln(stderr, cmd+":", err)
		return 1
	}
	if code < 200 || code > 299 {
		fmt.Fprintln(stderr, problemLine(code, data))
		return 1
	}
	fmt.Fprintln(stdout, strings.TrimRight(string(data), "\r\n"))
	return 0
}
