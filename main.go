package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	nonce = hex.EncodeToString(b)
	l, e := net.Listen("tcp", addr)
	if e != nil {
		fmt.Println("Port busy. Close any previous Mojian window. Press Enter.")
		fmt.Scanln()
		return
	}
	fmt.Println("Mojian v0.5  |  " + origin + "\nKeep this window open. Press Ctrl+C to stop.")
	if runtime.GOOS == "windows" {
		exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", origin).Start()
	}
	server := http.Server{Handler: http.HandlerFunc(handler), ReadTimeout: 10 * time.Second, WriteTimeout: 125 * time.Second, IdleTimeout: 60 * time.Second}
	server.Serve(l)
}
