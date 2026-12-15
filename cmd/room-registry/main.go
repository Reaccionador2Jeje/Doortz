package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Reaccionador2Jeje/Doortz/internal/registry"
)

func main() {
	addr:=flag.String("listen",":8080","HTTP listen address")
	root:=flag.String("data","./room-registry-data","package storage directory")
	flag.Parse()
	token:=os.Getenv("ROOM_REGISTRY_TOKEN")
	if token=="" { log.Fatal("ROOM_REGISTRY_TOKEN is required; set a private publishing token") }
	abs,err:=filepath.Abs(*root); if err!=nil{log.Fatal(err)}
	if err=os.MkdirAll(abs,0755);err!=nil{log.Fatal(err)}
	s:=&registry.Server{Root:abs,Token:token,MaxUpload:32<<20}
	fmt.Printf("Room Registry listening on %s (storage: %s)\n",*addr,abs)
	log.Fatal(http.ListenAndServe(*addr,s.Handler()))
}
