package main

import (
	"fmt"

	camerainput "bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components/assets/cameraInput"
	"gopkg.in/yaml.v3"
)

func main() {
	data, _ := yaml.Marshal(camerainput.Schema)
	fmt.Println(string(data))
}
