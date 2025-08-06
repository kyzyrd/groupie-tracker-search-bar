package main

import (
	"fmt"
	"groupie-tracker/masterhandler"
	"net/http"
	"os"
)

//---------------------------------------------------------------------------------------|

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: ./server <static_dir_path>\n") // update the message
		os.Exit(1)
	}
	browserSrc := "/src/"
	realSrc := os.Args[1]

	ip := "localhost"
	port := 8080

	mh, err := masterhandler.CreateNewMasterHandler("../templates")
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	http.Handle(browserSrc, http.StripPrefix(browserSrc, http.FileServer(http.Dir(realSrc))))
	http.HandleFunc("/", mh.Home)
	http.HandleFunc("/fullcard/", mh.Card)

	addr := fmt.Sprintf("%s:%d", ip, port)
	fmt.Printf("server runing on {http://%s}\n", addr)
	err = http.ListenAndServe(addr, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
