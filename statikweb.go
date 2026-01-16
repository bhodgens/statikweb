package main

import (
    "github.com/rakyll/statik/fs"
   _ "./statik" // TODO: Replace with the absolute import path
    "fmt"
    "os"
    "strings"
    "log"
    "net/http"
)

func main() {
    var SvcPort string = ":2200"
    if strings.Contains(os.Args[1], "-p") {
        SvcPort = fmt.Sprint(":", os.Args[2])
    } else {
        fmt.Println("Port number not specified with -p, using default: 8081")
        SvcPort = ":8081"
    }
    statikFS, err := fs.New()
    if err != nil {
        log.Fatal(err)
    }

    // Serve the contents over HTTP.
    http.Handle("/", http.StripPrefix("/", http.FileServer(statikFS)))
    fmt.Println("default port:", SvcPort)
    http.ListenAndServe(SvcPort, nil)
}
