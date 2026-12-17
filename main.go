package main

import "fmt"

type ResumoFinanceiro struct {
	Transacoes []Transacao
}

type Transacao struct {
	Descricao string
	Valor     float64
	Tipo      string // "Receita" ou "Despesa"
	Categoria string
}

func (r *ResumoFinanceiro) AdicionarTransacao(t Transacao) error {
	if t.Descricao == "" {
		return fmt.Errorf("a descrição da transação é obrigatória")
	}

	if t.Categoria == "" {
		return fmt.Errorf("a categoria da transação é obrigatória")
	}

	if t.Valor <= 0 {
		return fmt.Errorf("o valor da transação deve ser maior que zero")
	}

	if t.Tipo != "Receita" && t.Tipo != "Despesa" {
		return fmt.Errorf("o tipo da transação deve ser 'Receita' ou 'Despesa'")
	}

	r.Transacoes = append(r.Transacoes, t)
	return nil
}

func (r ResumoFinanceiro) CalcularReceitas() float64 {
	totalReceitas := 0.0

	for _, t := range r.Transacoes {
		if t.Tipo == "Receita" {
			totalReceitas += t.Valor
		}
	}

	return totalReceitas
}

func (r ResumoFinanceiro) CalcularDespesas() float64 {
	totalDespesas := 0.0

	for _, t := range r.Transacoes {
		if t.Tipo == "Despesa" {
			totalDespesas += t.Valor
		}
	}

	return totalDespesas
}

func (r ResumoFinanceiro) CalcularSaldo() float64 {
	return r.CalcularReceitas() - r.CalcularDespesas()
}

func (r ResumoFinanceiro) CalcularReceitaComprometida() float64 {
	totalDespesas := r.CalcularDespesas()
	totalReceitas := r.CalcularReceitas()

	if totalReceitas == 0 {
		return 0
	}

	return (totalDespesas / totalReceitas) * 100
}

func (r ResumoFinanceiro) ObterStatusFinanceiro() string {
	saldo := r.CalcularSaldo()

	if saldo > 0 {
		return "Positivo"
	} else if saldo < 0 {
		return "Negativo"
	} else {
		return "Neutro"
	}
}

func (r ResumoFinanceiro) ObterDespesasPorCategoria() map[string]float64 {
	categorias := make(map[string]float64)

	for _, t := range r.Transacoes {
		if t.Tipo == "Despesa" {
			categorias[t.Categoria] += t.Valor
		}
	}

	return categorias
}

func (r ResumoFinanceiro) ExibirResumo() error {
	fmt.Println("=== Ninho - Resumo financeiro ===\n")
	fmt.Printf("Total de transações: %d\n", len(r.Transacoes))

	fmt.Printf("Receita: %.2f\n", r.CalcularReceitas())
	fmt.Printf("Despesa: %.2f\n", r.CalcularDespesas())
	fmt.Printf("Saldo: %.2f\n", r.CalcularSaldo())
	fmt.Printf("Receita Comprometida: %.2f%%\n", r.CalcularReceitaComprometida())
	fmt.Printf("Status Financeiro: %s\n", r.ObterStatusFinanceiro())

	despesasPorCategoria := r.ObterDespesasPorCategoria()
	if len(despesasPorCategoria) > 0 {
		fmt.Println("=== Despesas por categoria ===")
		for categoria, valor := range despesasPorCategoria {
			fmt.Printf("- %s: %.2f\n", categoria, valor)
		}
	} else {
		fmt.Println("Nenhuma despesa registrada.")
	}

	return nil
}

func main() {
	r := ResumoFinanceiro{
		Transacoes: []Transacao{
			{
				Descricao: "Salário",
				Valor:     5000,
				Tipo:      "Receita",
				Categoria: "Trabalho",
			},
			{
				Descricao: "Freelance",
				Valor:     500,
				Tipo:      "Receita",
				Categoria: "Trabalho",
			},
			{
				Descricao: "Aluguel",
				Valor:     1680,
				Tipo:      "Despesa",
				Categoria: "Moradia",
			},
			{
				Descricao: "Supermercado",
				Valor:     600,
				Tipo:      "Despesa",
				Categoria: "Alimentação",
			},
			{
				Descricao: "Padaria",
				Valor:     150,
				Tipo:      "Despesa",
				Categoria: "Alimentação",
			},
			{
				Descricao: "Combustível",
				Valor:     400,
				Tipo:      "Despesa",
				Categoria: "Transporte",
			},
			{
				Descricao: "Internet",
				Valor:     120,
				Tipo:      "Despesa",
				Categoria: "Moradia",
			},
		},
	}

	if err := r.ExibirResumo(); err != nil {
		fmt.Println(err)
		return
	}
}
