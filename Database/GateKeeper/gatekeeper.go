package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"database/pb"

	"google.golang.org/grpc"
)

var dbClient pb.DBNodeClient


func main() {
    // Connect to DB Node
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("failed to connect DB node: %v", err)
    }
    defer conn.Close()
    dbClient = pb.NewDBNodeClient(conn)

    http.HandleFunc("/put", putHandler)
    http.HandleFunc("/get", getHandler)

    fmt.Println("Gatekeeper HTTP server running on :8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func putHandler(w http.ResponseWriter, r *http.Request) {
    key := r.URL.Query().Get("key")
    value := r.URL.Query().Get("value")

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    _, err := dbClient.Put(ctx, &pb.PutRequest{Key: key, Value: value})
    if err != nil {
        http.Error(w, "failed to put", http.StatusInternalServerError)
        return
    }
    fmt.Fprintf(w, "OK")
}

func getHandler(w http.ResponseWriter, r *http.Request) {
    key := r.URL.Query().Get("key")

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    res, err := dbClient.Get(ctx, &pb.GetRequest{Key: key})
    if err != nil {
        http.Error(w, "failed to get", http.StatusInternalServerError)
        return
    }

    if res.Found {
        fmt.Fprintf(w, "VALUE %s", res.Value)
    } else {
        fmt.Fprintf(w, "NOTFOUND")
    }
}
