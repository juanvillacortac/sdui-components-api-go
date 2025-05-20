package main

import (
	"embed"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/handlers"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/proto"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/config"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/server"
	"go.mnc.gt/log"
)

var (
	//go:embed proto
	protoFilesFs embed.FS

	address = config.GetString("server.address")
)

//go:generate go run ./cmd/manager gen-handlers

func main() {
	server.InitEnvironment()

	srv := server.NewServer(
		server.WithProdMode(catalogs.IsProd),
		server.WithDebugRoute(catalogs.SpecialRoutes.DebugRoute),
		server.WithSwagger(catalogs.SpecialRoutes.SwaggerRoute, proto.SwaggerJsonDoc),
		server.WithServices(handlers.RegisterServicesFns),
		server.WithProtosDownload(protoFilesFs, catalogs.SpecialRoutes.ProtosDownload, "proto"),
	)

	log.Debugf("Initializing gRPC server on address: %s", address)
	if err := srv.Listen(address); err != nil {
		log.Fatal(err)
	}
}
