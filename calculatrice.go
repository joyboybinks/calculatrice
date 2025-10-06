package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var history []string
var currentIndex int = -1

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("=== Calculatrice scientifique console ===")
	fmt.Println("Commandes : 'prev', 'next', 'export', 'exit'")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()

		switch strings.TrimSpace(input) {
		case "exit":
			return
		case "prev":
			if currentIndex > 0 {
				currentIndex--
				fmt.Println("Historique :", history[currentIndex])
			} else {
				fmt.Println("Début de l'historique")
			}
			continue
		case "next":
			if currentIndex < len(history)-1 {
				currentIndex++
				fmt.Println("Historique :", history[currentIndex])
			} else {
				fmt.Println("Fin de l'historique")
			}
			continue
		case "export":
			if err := exportHistory(); err != nil {
				fmt.Println("Erreur export :", err)
			} else {
				fmt.Println("Historique exporté dans historique.txt")
			}
			continue
		}

		result, err := evaluate(input)
		if err != nil {
			fmt.Println("Erreur :", err)
			continue
		}
		output := fmt.Sprintf("%s = %f", input, result)
		fmt.Println(output)
		history = append(history, output)
		currentIndex = len(history) - 1
	}
}

func exportHistory() error {
	file, err := os.Create("historique.txt")
	if err != nil {
		return err
	}
	defer file.Close()
	for _, entry := range history {
		if _, err := file.WriteString(entry + "\n"); err != nil {
			return err
		}
	}
	return nil
}

// Évaluation principale
func evaluate(expr string) (float64, error) {
	// Supprimer tous les espaces
	expr = strings.ReplaceAll(expr, " ", "")
	// Remplacer les constantes
	expr = strings.ReplaceAll(expr, "pi", fmt.Sprintf("%f", math.Pi))
	expr = strings.ReplaceAll(expr, "e", fmt.Sprintf("%f", math.E))
	return evalExpr(expr)
}

// Évaluation récursive avec fonctions et parenthèses
func evalExpr(expr string) (float64, error) {
	// Traiter les parenthèses les plus internes d'abord
	for {
		start := strings.LastIndex(expr, "(")
		if start == -1 {
			break
		}
		end := strings.Index(expr[start:], ")")
		if end == -1 {
			return 0, fmt.Errorf("parenthèse fermante manquante")
		}
		end = start + end
		val, err := evalExpr(expr[start+1 : end])
		if err != nil {
			return 0, err
		}
		expr = expr[:start] + fmt.Sprintf("%f", val) + expr[end+1:]
	}

	// Traiter toutes les fonctions
	funcs := map[string]func(float64) (float64, error){
		"sin": func(v float64) (float64, error) { return math.Sin(v), nil },
		"cos": func(v float64) (float64, error) { return math.Cos(v), nil },
		"tan": func(v float64) (float64, error) { return math.Tan(v), nil },
		"sqrt": func(v float64) (float64, error) {
			if v < 0 {
				return 0, fmt.Errorf("racine carrée négative")
			}
			return math.Sqrt(v), nil
		},
		"ln": func(v float64) (float64, error) {
			if v <= 0 {
				return 0, fmt.Errorf("logarithme népérien invalide")
			}
			return math.Log(v), nil
		},
		"log": func(v float64) (float64, error) {
			if v <= 0 {
				return 0, fmt.Errorf("logarithme invalide")
			}
			return math.Log10(v), nil
		},
	}

	for name, fn := range funcs {
		for {
			idx := strings.Index(expr, name)
			if idx == -1 {
				break
			}
			// Sauter tout espace après le nom
			startParen := idx + len(name)
			for startParen < len(expr) && expr[startParen] == ' ' {
				startParen++
			}
			if startParen >= len(expr) || expr[startParen] != '(' {
				return 0, fmt.Errorf("fonction %s malformée", name)
			}
			// Extraire la sous-expression
			start := startParen + 1
			count := 1
			end := start
			for end < len(expr) && count > 0 {
				if expr[end] == '(' {
					count++
				} else if expr[end] == ')' {
					count--
				}
				end++
			}
			if count != 0 {
				return 0, fmt.Errorf("parenthèses manquantes pour %s", name)
			}
			val, err := evalExpr(expr[start : end-1])
			if err != nil {
				return 0, err
			}
			res, err := fn(val)
			if err != nil {
				return 0, err
			}
			expr = expr[:idx] + fmt.Sprintf("%f", res) + expr[end:]
		}
	}

	// Maintenant il ne reste que des nombres et opérateurs
	return evalSimple(expr)
}

// Évaluation finale + - * / ^
func evalSimple(expr string) (float64, error) {
	if expr == "" {
		return 0, fmt.Errorf("expression vide")
	}

	tokens := []string{}
	num := ""
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if (c >= '0' && c <= '9') || c == '.' || (c == '-' && (i == 0 || expr[i-1] == '(')) {
			num += string(c)
		} else {
			if num != "" {
				tokens = append(tokens, num)
				num = ""
			}
			tokens = append(tokens, string(c))
		}
	}
	if num != "" {
		tokens = append(tokens, num)
	}

	// Exposants ^
	for i := 0; i < len(tokens); i++ {
		if tokens[i] == "^" {
			a, _ := strconv.ParseFloat(tokens[i-1], 64)
			b, _ := strconv.ParseFloat(tokens[i+1], 64)
			tokens[i-1] = fmt.Sprintf("%f", math.Pow(a, b))
			tokens = append(tokens[:i], tokens[i+2:]...)
			i--
		}
	}

	// Multiplication * et division /
	for i := 0; i < len(tokens); i++ {
		if tokens[i] == "*" || tokens[i] == "/" {
			a, _ := strconv.ParseFloat(tokens[i-1], 64)
			b, _ := strconv.ParseFloat(tokens[i+1], 64)
			var val float64
			if tokens[i] == "*" {
				val = a * b
			} else {
				if b == 0 {
					return 0, fmt.Errorf("division par zéro")
				}
				val = a / b
			}
			tokens[i-1] = fmt.Sprintf("%f", val)
			tokens = append(tokens[:i], tokens[i+2:]...)
			i--
		}
	}

	// Addition + et soustraction -
	for i := 0; i < len(tokens); i++ {
		if tokens[i] == "+" || tokens[i] == "-" {
			a, _ := strconv.ParseFloat(tokens[i-1], 64)
			b, _ := strconv.ParseFloat(tokens[i+1], 64)
			var val float64
			if tokens[i] == "+" {
				val = a + b
			} else {
				val = a - b
			}
			tokens[i-1] = fmt.Sprintf("%f", val)
			tokens = append(tokens[:i], tokens[i+2:]...)
			i--
		}
	}

	return strconv.ParseFloat(tokens[0], 64)
}
