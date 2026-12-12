// Command server はドキュメント管理 API を :8080 で起動します。
package main

import (
	"log"

	"github.com/kokeshiM0chi/lean-go-api-check/internal/store"
	"github.com/kokeshiM0chi/lean-go-api-check/server"
)

func main() {
	r := server.New(store.New(server.DemoDocs()), server.DemoAccounts())
	log.Fatal(r.Run(":8080"))
}
