package main

import (
	"bytes"
	"context"
	"fmt"
	"go/format"
	"os"
	"path"
	"regexp"
	"strings"
	"text/template"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/internal"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine"
	"github.com/spf13/cobra"
)

var genHandlersTemplate = `// Code generated. DO NOT EDIT UNLESS NECESSARY

package {{ .Pkg }}

import (
{{- range .Components }}
	{{ .Pkg }} "{{ .PkgPath }}"
{{- end }}
)

{{- if .DeclareVariable }}
var {{ .VariableName }} map[string]any
{{- end }}

func init() {
	{{ .VariableName }} = map[string]any{
	{{- range .Components }}
		"{{ .Name }}": {{.Pkg}}.ComponentHandler,
	{{- end }}
	}
}`

type genHandlersTemplateData struct {
	Pkg             string
	VariableName    string
	DeclareVariable bool
	Components      []struct {
		Pkg     string
		PkgPath string
		Name    string
	}
}

var genHandlersCmd = &cobra.Command{
	Use:     "gen-handlers",
	Short:   "Generate components handlers map",
	Example: "dyn-pages components gen-handlers",
	Run: func(cmd *cobra.Command, args []string) {
		genHandlers()
	},
}

func genHandlers() error {
	repo := engine.NewFSRepository(os.DirFS("catalogs/components"), "", "assets")
	components, err := repo.GetComponentKeys(context.Background())
	cobra.CheckErr(err)
	data := genHandlersTemplateData{
		Pkg:             "components",
		DeclareVariable: false,
		VariableName:    "ComponentsHandlersMap",
	}
	componentsData, err := repo.GetComponents(context.Background(), components)
	cobra.CheckErr(err)
	for _, component := range components {
		componentData, ok := componentsData[component]
		if !ok {
			continue
		}
		if len(componentData.Scripts) == 0 || componentData.ScriptType != engine.GoScript {
			continue
		}
		name := fmt.Sprint(component)
		data.Components = append(data.Components, struct {
			Pkg     string
			PkgPath string
			Name    string
		}{
			Pkg:     strings.ToLower(regexp.MustCompile(`[^a-zA-Z]+`).ReplaceAllString(name, "")),
			PkgPath: path.Join("bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components/assets", name),
			Name:    name,
		})
	}
	templ, err := template.New("data.go").Parse(genHandlersTemplate)
	cobra.CheckErr(err)

	buff := bytes.Buffer{}

	err = templ.Execute(&buff, data)
	cobra.CheckErr(err)

	formatted, err := format.Source([]byte(buff.Bytes()))
	cobra.CheckErr(err)

	output := "catalogs/components/handlers_map.go"
	fmt.Println("Writting file \"" + output + "\"")
	return internal.WriteFile(output, formatted)
}

func init() {
	componentsCmd.AddCommand(genHandlersCmd)
}
