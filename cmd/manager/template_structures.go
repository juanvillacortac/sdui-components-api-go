package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/internal"
	jsontostructv2 "bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/internal/jsonstructv2"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/runtimes"
	"github.com/iancoleman/strcase"
	"github.com/spf13/cobra"
)

const footer = `
func ($PKG$ $TYPE$) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap($PKG$)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func New$TYPE$FromMap(data map[string]any) $TYPE$ {
	var $PKG$ $TYPE$
	if err := dynpages.UnmarshalMap(data, &$PKG$); err != nil {
		return $TYPE${}
	}
	return $PKG$
}
`

var templateStructuresCmd = &cobra.Command{
	Use:   "gen-structs [name]",
	Short: "Generate template structures based in the JSON schema",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		legacy, _ := cmd.Flags().GetBool("legacy")
		lang, err := cmd.Flags().GetString("lang")
		cobra.CheckErr(err)
		genStructs(args[0], lang, legacy, false)
	},
}

func init() {
	componentsCmd.AddCommand(templateStructuresCmd)
	templateStructuresCmd.Flags().String("lang", "es", "specify the context language for locales")
}

func genStructs(name, lang string, legacy, silent bool) {
	r := strings.NewReplacer("/", "_", ".", "_", "~", "_", "-", "_")
	pkgName := r.Replace(regexp.MustCompile(`^\d+`).ReplaceAllString(name, ""))
	r = strings.NewReplacer(
		"$TYPE$", strcase.ToCamel(r.Replace(pkgName))+"Template",
		"$PKG$", runtimes.GenPkgName(name),
	)

	pkgName = r.Replace("$PKG$")

	repo := engine.NewFSRepository(os.DirFS("catalogs/components"), "", "assets")

	components, err := repo.GetComponents(context.Background(), []string{name})
	cobra.CheckErr(err)
	component := components[name]

	generalParams := api.GeneralParams{
		Lang:     lang,
		Platform: api.PlatformUnknown,
	}
	ctx := context.WithValue(context.Background(), dynpages.GeneralParamsRenderContextKey, generalParams)
	ctx = component.SetSafeHandlerHelpersContext(ctx)

	var builder strings.Builder
	template, err := component.TransformTemplate(ctx)
	cobra.CheckErr(err)
	component.Template = template
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	cobra.CheckErr(enc.Encode(component.Template))

	buf := bytes.NewBuffer(b.Bytes())

	generator := jsontostructv2.NewGenerator(r.Replace("$TYPE$"), pkgName)
	generated, err := generator.ConvertToStructs(buf.String())
	cobra.CheckErr(err)
	generated, err = jsontostructv2.AddImportsToCode(generated, []string{
		path.Join("bitbucket.org/bakingthecookie/sdui-core-go", "pkg/dynpages"),
	})
	cobra.CheckErr(err)
	formatted, err := format.Source([]byte(generated))
	cobra.CheckErr(err)
	builder.Write(formatted)

	if component.Template == nil {
		component.Template = make(map[string]any)
	}
	_, err = builder.WriteString(r.Replace(footer))
	cobra.CheckErr(err)
	path := filepath.Join(catalogs.ComponentsBasePath, name, "template_structures.go")
	if !silent {
		fmt.Println("Writting file \"" + path + "\"")
	}
	err = internal.WriteFile(path, []byte(builder.String()))
	cobra.CheckErr(err)
}
