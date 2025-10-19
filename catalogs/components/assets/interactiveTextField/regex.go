package interactivetextfield

import (
	"regexp"
	"strings"
)

// CharType define el tipo de caracteres que una expresión regular parece admitir.
type CharType int

// Usamos un enum para representar los posibles resultados de forma clara.
const (
	// Unknown se usa si la expresión regular no es válida.
	Unknown CharType = iota
	// NumericOnly indica que la expresión regular solo admite números.
	NumericOnly
	// AlphanumericOnly indica que la expresión regular solo admite letras y números.
	AlphanumericOnly
	// ContainsOther indica que la expresión regular admite otros símbolos o caracteres.
	ContainsOther
)

// String() permite que el tipo CharType se imprima de forma legible.
func (ct CharType) String() string {
	switch ct {
	case NumericOnly:
		return "Numérica"
	case AlphanumericOnly:
		return "Alfanumérica"
	case ContainsOther:
		return "Contiene Otros Caracteres"
	default:
		return "Desconocida o Inválida"
	}
}

const (
	numericChars      = "0123456789"
	alphaChars        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alphanumericChars = numericChars + alphaChars
	// Un conjunto representativo de símbolos para probar como contra-ejemplos.
	symbolChars = `!@#$%^&*()_+-=[]{};':"\|,.<>/?~ `
)

// isRestrictedTo comprueba si una expresión regular compilada solo admite caracteres
// de un conjunto permitido, probando con contra-ejemplos.
func isRestrictedTo(re *regexp.Regexp, allowedSet string) bool {
	// 1. Prueba Negativa: ¿Coincide con algún carácter NO permitido?
	// Combinamos todos los caracteres posibles y eliminamos los permitidos.
	forbiddenChars := symbolChars + alphanumericChars
	if allowedSet == numericChars {
		// Si solo permitimos números, las letras también están prohibidas.
		forbiddenChars = symbolChars + alphaChars
	} else if allowedSet == alphanumericChars {
		// Si permitimos alfanuméricos, solo los símbolos están prohibidos.
		forbiddenChars = symbolChars
	}

	for _, char := range forbiddenChars {
		testStr := string(char)
		// Si la expresión regular coincide con un solo carácter prohibido,
		// entonces no está restringida al conjunto permitido.
		if re.MatchString(testStr) {
			return false
		}
	}

	// 2. Prueba Positiva: ¿Coincide con una cadena de caracteres SÍ permitidos?
	// Esto es importante para descartar regex que no coinciden con nada útil (ej. "^$").
	// Si la regex no puede coincidir con una cadena de ejemplo válida, no la consideramos
	// como "numérica" o "alfanumérica" en un sentido práctico.
	if !re.MatchString(allowedSet) {
		// Hacemos una prueba adicional para regex que requieren un formato específico,
		// como por ejemplo, solo 3 dígitos.
		testSample := string(allowedSet[0])
		if !re.MatchString(testSample) && !re.MatchString(strings.Repeat(testSample, 10)) {
			return false
		}
	}

	return true
}

// AnalyzeRegex toma una cadena de expresión regular y determina si parece
// estar restringida a caracteres numéricos o alfanuméricos.
func AnalyzeRegex(pattern string) CharType {
	re, err := regexp.Compile(pattern)
	if err != nil {
		// Si la expresión regular ni siquiera es válida, no podemos analizarla.
		return Unknown
	}

	// Comprobamos la restricción más estricta primero.
	if isRestrictedTo(re, numericChars) {
		return NumericOnly
	}

	// Si no es solo numérica, comprobamos si es alfanumérica.
	if isRestrictedTo(re, alphanumericChars) {
		return AlphanumericOnly
	}

	// Si ninguna de las anteriores es cierta, admite otros caracteres.
	return ContainsOther
}
