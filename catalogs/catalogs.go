package catalogs

import (
	"os"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/config"
)

var (
	IsProd = os.Getenv("MODE") == "PROD"

	SpecialRoutes = struct {
		DebugRoute     string
		SwaggerRoute   string
		ProtosDownload string
	}{
		DebugRoute:     "/api/components/debug",
		SwaggerRoute:   "/api/components/swagger",
		ProtosDownload: "/api/components/protos_download",
	}
)

const (
	CustomComponentsKeyPrefix = "$custom/"
)

func ClientAddress() string {
	return config.GetString("grpc.clientAddresses.components")
}
