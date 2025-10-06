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
	fmt.Println("Commandes spéciales : 'prev', 'next', 'export', 'exit'")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		input = strings.TrimSpace(input)

		switch input {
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
			err := exportHistory()
			if err != nil {
				fmt.Println("Erreur export :", err)
			} else {
				fmt.Println("Historique exporté dans historique.txt")
			}
			continue
		}

		result, err := evaluateExpression(input)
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
		_, err := file.WriteString(entry + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}

// Évaluation d'expressions avec fonctions scientifiques et parenthèses
func evaluateExpression(expr string) (float64, error) {
	expr = strings.ReplaceAll(expr, "pi", fmt.Sprintf("%f", math.Pi))
	expr = strings.ReplaceAll(expr, "e", fmt.Sprintf("%f", math.E))
	expr = strings.ReplaceAll(expr, " ", "")

	// Gestion des parenthèses
	for strings.Contains(expr, "(") {
		start := strings.LastIndex(expr, "(")
		end := strings.Index(expr[start:], ")") + start
		if end < start {
			return 0, fmt.Errorf("parenthèses manquantes")
		}
		inside := expr[start+1 : end]
		val, err := evaluateExpression(inside)
		if err != nil {
			return 0, err
		}
		expr = expr[:start] + fmt.Sprintf("%f", val) + expr[end+1:]
	}

	// Fonctions scientifiques
	funcNames := []string{"sin", "cos", "tan", "sqrt", "log", "ln"}
	for _, f := range funcNames {
		for strings.Contains(expr, f+"(") {
			start := strings.Index(expr, f+"(") + len(f) + 1
			count := 1
			j := start
			for j < len(expr) && count > 0 {
				if expr[j] == '(' {
					count++
				} else if expr[j] == ')' {
					count--
				}
				j++
			}
			inside := expr[start : j-1]
			val, err := evaluateExpression(inside)
			if err != nil {
				return 0, err
			}
			var res float64
			switch f {
			case "sin":
				res = math.Sin(val)
			case "cos":
				res = math.Cos(val)
			case "tan":
				res = math.Tan(val)
			case "sqrt":
				if val < 0 {
					return 0, fmt.Errorf("racine carrée négative")
				}
				res = math.Sqrt(val)
			case "log":
				if val <= 0 {
					return 0, fmt.Errorf("logarithme invalide")
				}
				res = math.Log10(val)
			case "ln":
				if val <= 0 {
					return 0, fmt.Errorf("logarithme népérien invalide")
				}
				res = math.Log(val)
			}
			expr = strings.Replace(expr, f+"("+inside+")", fmt.Sprintf("%f", res), 1)
		}
	}

	// Évaluation finale
	return evalSimple(expr)
}

// Évaluation des opérations + - * / ^
func evalSimple(expr string) (float64, error) {
	tokens := []string{}
	num := ""
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if (c >= '0' && c <= '9') || c == '.' {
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

	// Exposants
	for i := 0; i < len(tokens); i++ {
		if tokens[i] == "^" {
			a, _ := strconv.ParseFloat(tokens[i-1], 64)
			b, _ := strconv.ParseFloat(tokens[i+1], 64)
			tokens[i-1] = fmt.Sprintf("%f", math.Pow(a, b))
			tokens = append(tokens[:i], tokens[i+2:]...)
			i--
		}
	}

	// Multiplication et division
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

	// Addition et soustraction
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