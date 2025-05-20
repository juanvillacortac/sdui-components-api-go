package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/assets"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/cmd/manager/internal"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/runtimes"
	"github.com/iancoleman/strcase"
	"github.com/spf13/cobra"
)

type createConfigStruct struct {
	scriptOnly   bool
	templateOnly bool
}

var createConfig createConfigStruct

var createCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Scaffold a new component",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		scriptExt, err := cmd.Flags().GetString("lang")
		cobra.CheckErr(err)
		r := strings.NewReplacer("/", "_", ".", "_", "~", "_", "-", "_")
		pkgName := r.Replace(regexp.MustCompile(`^\d+`).ReplaceAllString(name, ""))
		r = strings.NewReplacer(
			"$NAME$", name,
			"$TYPE$", strcase.ToCamel(r.Replace(pkgName))+"Template",
			"$PKG$", runtimes.GenPkgName(name),
			"$LIB$", "bitbucket.org/bakingthecookie/sdui-core-go",
		)
		pkgName = r.Replace("$PKG$")
		if !createConfig.templateOnly {
			scriptTemplate := "script"
			if createConfig.scriptOnly {
				scriptTemplate = "script-only"
			}
			targetExt := scriptExt
			if targetExt == "go" {
				targetExt = "goscript"
			}
			script, _ := assets.AssetsFS.ReadFile(fmt.Sprintf("components/%s.%s", scriptTemplate, targetExt))
			scriptMeta, _ := assets.AssetsFS.ReadFile("components/meta.goscript")
			output := filepath.Join(catalogs.ComponentsBasePath, name, "script."+scriptExt)
			outputMeta := filepath.Join(catalogs.ComponentsBasePath, name, "meta."+scriptExt)
			if err := internal.WriteFile(output, []byte(r.Replace(string(script)))); err != nil {
				cobra.CheckErr(err)
				return
			}
			if err := internal.WriteFile(outputMeta, []byte(r.Replace(string(scriptMeta)))); err != nil {
				cobra.CheckErr(err)
				return
			}
		}

		defaultPageConfig := dynpages.ComponentOptions{
			Editor: dynpages.ComponentEditorOptions{
				Name:    name,
				Visible: true,
			},
			DefaultMeta: make(map[string]any),
		}
		configData, _ := json.MarshalIndent(defaultPageConfig, "", "  ")
		output := filepath.Join(catalogs.ComponentsBasePath, name, "config.json")
		if err := internal.WriteFile(output, configData); err != nil {
			cobra.CheckErr(err)
			return
		}
		schemaData, _ := assets.AssetsFS.ReadFile("components/schema.yaml")
		outputSchema := filepath.Join(catalogs.ComponentsBasePath, name, "schema.yaml")
		if err := internal.WriteFile(outputSchema, schemaData); err != nil {
			cobra.CheckErr(err)
			return
		}

		if !createConfig.scriptOnly {
			script, _ := assets.AssetsFS.ReadFile("components/template.json")
			output := filepath.Join(catalogs.ComponentsBasePath, name, "template.json")
			if err := internal.WriteFile(output, []byte(r.Replace(r.Replace(string(script))))); err != nil {
				cobra.CheckErr(err)
				return
			}
			genStructs(args[0], scriptExt, false, false)
			genHandlers()
		}
	},
}

func init() {
	componentsCmd.AddCommand(createCmd)

	createCmd.Flags().String("lang", "go", "lang for the script (allowed: \"go\")")
	createCmd.Flags().BoolVar(&createConfig.scriptOnly, "script-only", false, "create a page with only a script")
	createCmd.Flags().BoolVar(&createConfig.templateOnly, "static", false, "create a page with only a json template, without scripting")
}
