package jsontostructv2

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"strings"
	"unicode"

	"github.com/fatih/camelcase"
)

//nolint:gochecknoglobals
var (
	defaultAbbreviations = map[string]bool{
		"ACL":   true,
		"API":   true,
		"DB":    true,
		"HTTP":  true,
		"HTTPS": true,
		"ID":    true,
		"JSON":  true,
		"OS":    true,
		"SQL":   true,
		"SSH":   true,
		"URI":   true,
		"URL":   true,
		"UUID":  true,
		"XML":   true,
		"YAML":  true,
	}
)

// DefaultExportNameFunc returns the exported name for name.
func jsonExportName(name string) string {
	components := SplitComponents(name)
	for i, component := range components {
		switch {
		case component == "":
			// do nothing
		case defaultAbbreviations[strings.ToUpper(component)]:
			components[i] = strings.ToUpper(component)
		case component == strings.ToUpper(component):
			runes := []rune(component)
			components[i] = string(runes[0]) + strings.ToLower(string(runes[1:]))
		default:
			runes := []rune(component)
			runes[0] = unicode.ToUpper(runes[0])
			components[i] = string(runes)
		}
	}
	runes := []rune(strings.Join(components, ""))
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			runes[i] = '_'
		}
	}
	exportName := string(runes)
	if !unicode.IsLetter(runes[0]) && runes[0] != '_' {
		exportName = "_" + exportName
	}
	return exportName
}

// SplitComponents splits name into components. name may be kebab case, snake
// case, or camel case.
func SplitComponents(name string) []string {
	switch {
	case strings.ContainsRune(name, '-'):
		return strings.Split(name, "-")
	case strings.ContainsRune(name, '_'):
		return strings.Split(name, "_")
	default:
		return camelcase.Split(name)
	}
}

func AddImportsToCode(sourceCode string, importsToAdd []string) (string, error) {
	// Crear un fileset para parsear el código
	fset := token.NewFileSet()

	// Parsear el código Go
	f, err := parser.ParseFile(fset, "", sourceCode, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("error al parsear código: %w", err)
	}

	// Crear map para realizar seguimiento de imports existentes
	existingImports := make(map[string]bool)
	for _, imp := range f.Imports {
		// Remover comillas de los imports
		path := strings.Trim(imp.Path.Value, "\"")
		existingImports[path] = true
	}

	// Verificar qué imports necesitan ser añadidos
	var newImports []*ast.ImportSpec
	for _, imp := range importsToAdd {
		// Si el import ya existe, ignorarlo
		if _, exists := existingImports[imp]; !exists {
			// Crear un nuevo spec de import
			newImport := &ast.ImportSpec{
				Path: &ast.BasicLit{
					Kind:  token.STRING,
					Value: fmt.Sprintf("%q", imp),
				},
			}
			newImports = append(newImports, newImport)
		}
	}

	// Si no hay nuevos imports, devolver el código original
	if len(newImports) == 0 {
		return sourceCode, nil
	}

	// Buscar si ya existe una sección de imports
	var importDecl *ast.GenDecl
	for _, decl := range f.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if ok && genDecl.Tok == token.IMPORT {
			importDecl = genDecl
			break
		}
	}

	// Si existe una sección de imports, añadir los nuevos imports
	if importDecl != nil {
		for _, newImport := range newImports {
			importDecl.Specs = append(importDecl.Specs, newImport)
		}
	} else {
		// Crear una nueva declaración de imports
		specs := make([]ast.Spec, len(newImports))
		for i, imp := range newImports {
			specs[i] = imp
		}

		importDecl = &ast.GenDecl{
			Tok:   token.IMPORT,
			Specs: specs,
		}

		// Insertar la declaración de importación después de la declaración del paquete
		newDecls := make([]ast.Decl, 0, len(f.Decls)+1)
		newDecls = append(newDecls, importDecl)

		// Añadir el resto de declaraciones
		newDecls = append(newDecls, f.Decls...)
		f.Decls = newDecls
	}

	// Formatear el resultado
	var buf bytes.Buffer
	printer.Fprint(&buf, fset, f)

	// Aplicar gofmt para asegurar que está correctamente formateado
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return "", fmt.Errorf("error al formatear código: %w", err)
	}

	return string(formatted), nil
}
