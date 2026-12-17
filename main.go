package main

import "fmt"

func (r ResumoFinanceiro) CalcularSaldo() float64 {
	return r.Receita - r.Despesas
}

func (r ResumoFinanceiro) CalcularReceitaComprometida() (float64, error) {
	if r.Receita <= 0 {
		return 0, fmt.Errorf("a receita deve ser maior que zero")
	}

	return r.Despesas / r.Receita * 100, nil
}

func (r ResumoFinanceiro) ObterStatusFinanceiro() string {
	saldo := r.CalcularSaldo()
	if saldo > 0 {
		return "Positivo"
	}

	if saldo < 0 {
		return "Negativo"
	}

	return "Zerado"
}

func (r *ResumoFinanceiro) AdicionarReceita(novaReceita float64) {
	r.Receita += novaReceita
}

func (r *ResumoFinanceiro) AdicionarDespesa(novaDespesa float64) {
	r.Despesas += novaDespesa
}

type ResumoFinanceiro struct {
	Receita  float64
	Despesas float64
}

func (r ResumoFinanceiro) ExibirResumo() {
	r.AdicionarReceita(500)
	r.AdicionarDespesa(200)

	saldo := r.CalcularSaldo()
	porcentagem, err := r.CalcularReceitaComprometida()

	if err != nil {
		fmt.Println("Erro ao calcular a receita comprometida:", err)
		return
	}

	status := r.ObterStatusFinanceiro()

	fmt.Println("=== Ninho - Resumo financeiro ===")

	fmt.Printf("Receita: R$ %.2f\n", r.Receita)
	fmt.Printf("Despesas: R$ %.2f\n", r.Despesas)
	fmt.Printf("Saldo: R$ %.2f\n", saldo)
	fmt.Printf("Receita comprometida: %.0f%%\n", porcentagem)
	fmt.Printf("Status: %s\n", status)
}

func main() {
	r := ResumoFinanceiro{
		Receita:  5000,
		Despesas: 3200,
	}

	r.ExibirResumo()
}
