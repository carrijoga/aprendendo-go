package main

import "fmt"

func somar(receita, despesas float64) float64 {
	return receita - despesas
}

func main() {
	receitaMensal := 5000.00
	despesasMensais := 3200.00
	saldo := somar(receitaMensal, despesasMensais)
	status := "Positivo"
	if saldo >= 0 {
		status = "Negativo"
	}

	fmt.Println("=== Ninho - Resumo financeiro ===")

	fmt.Printf("Receita: R$ %.2f\n", receitaMensal)
	fmt.Printf("Despesas: R$ %.2f\n", despesasMensais)
	fmt.Printf("Saldo: R$ %.2f\n", saldo)
	fmt.Printf("Receita comprometida: %.0f%%\n", despesasMensais/receitaMensal*100)
	fmt.Printf("Status: %s\n", status)
}
