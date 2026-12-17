package main

import "fmt"

func calcularSaldo(receita, despesas float64) float64 {
	return receita - despesas
}

func calcularReceitaComprometida(receita, despesas float64) (float64, error) {
	if receita <= 0 {
		return 0, fmt.Errorf("a receita deve ser maior que zero")
	} else {
		return (despesas / receita) * 100, nil
	}
}

func obterStatusFinanceiro(saldo float64) string {
	if saldo > 0 {
		return "Positivo"
	} else if saldo < 0 {
		return "Negativo"
	} else {
		return "Zerado"
	}
}

func main() {
	receitaMensal := 1000.00
	despesasMensais := 3200.00

	saldo := calcularSaldo(receitaMensal, despesasMensais)
	porcentagem, err := calcularReceitaComprometida(receitaMensal, despesasMensais)

	if err != nil {
		fmt.Println("Erro ao calcular a receita comprometida:", err)
		return
	}

	status := obterStatusFinanceiro(saldo)

	fmt.Println("=== Ninho - Resumo financeiro ===")

	fmt.Printf("Receita: R$ %.2f\n", receitaMensal)
	fmt.Printf("Despesas: R$ %.2f\n", despesasMensais)
	fmt.Printf("Saldo: R$ %.2f\n", saldo)
	fmt.Printf("Receita comprometida: %.0f%%\n", porcentagem)
	fmt.Printf("Status: %s\n", status)
}
