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

func (r *ResumoFinanceiro) AdicionarReceita(novaReceita float64) error {
	if novaReceita < 0 {
		return fmt.Errorf("a receita não pode ser negativa")
	}
	r.Receita += novaReceita

	return nil
}

func (r *ResumoFinanceiro) AdicionarDespesa(novaDespesa float64) error {
	if novaDespesa < 0 {
		return fmt.Errorf("a despesa não pode ser negativa")
	}
	r.Despesas += novaDespesa

	return nil
}

type ResumoFinanceiro struct {
	Receita  float64
	Despesas float64
}

func (r ResumoFinanceiro) ExibirResumo() error {
	saldo := r.CalcularSaldo()
	porcentagem, err := r.CalcularReceitaComprometida()

	if err != nil {
		return err
	}

	status := r.ObterStatusFinanceiro()

	fmt.Println("=== Ninho - Resumo financeiro ===")

	fmt.Printf("Receita: R$ %.2f\n", r.Receita)
	fmt.Printf("Despesas: R$ %.2f\n", r.Despesas)
	fmt.Printf("Saldo: R$ %.2f\n", saldo)
	fmt.Printf("Receita comprometida: %.2f%%\n", porcentagem)
	fmt.Printf("Status: %s\n", status)
	return nil
}

func main() {
	r := ResumoFinanceiro{
		Receita:  3200,
		Despesas: 3200,
	}

	if err := r.AdicionarReceita(0); err != nil {
		fmt.Println(err)
		return
	}

	if err := r.AdicionarDespesa(0); err != nil {
		fmt.Println(err)
		return
	}

	if err := r.ExibirResumo(); err != nil {
		fmt.Println(err)
		return
	}
}
