package main

import "fmt"

type ResumoFinanceiro struct {
	repository TransacaoRepository
}

type TipoTransacao string

const (
	Receita TipoTransacao = "Receita"
	Despesa TipoTransacao = "Despesa"
)

type Transacao struct {
	Descricao string
	Valor     float64
	Tipo      TipoTransacao
	Categoria string
}

type TransacaoRepository interface {
	Adicionar(t Transacao) error
	Listar() []Transacao
}

type MemoryRepository struct {
	transacoes []Transacao
}

func (m *MemoryRepository) Adicionar(t Transacao) error {
	m.transacoes = append(m.transacoes, t)
	return nil
}

func (m *MemoryRepository) Listar() []Transacao {
	return m.transacoes
}

func NewResumoFinanceiro(repository TransacaoRepository) *ResumoFinanceiro {
	return &ResumoFinanceiro{
		repository: repository,
	}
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

	if t.Tipo != Receita && t.Tipo != Despesa {
		return fmt.Errorf("o tipo da transação deve ser 'Receita' ou 'Despesa'")
	}

	r.repository.Adicionar(t)
	return nil
}

func (r ResumoFinanceiro) CalcularReceitas() float64 {
	totalReceitas := 0.0

	for _, t := range r.repository.Listar() {
		if t.Tipo == Receita {
			totalReceitas += t.Valor
		}
	}

	return totalReceitas
}

func (r ResumoFinanceiro) CalcularDespesas() float64 {
	totalDespesas := 0.0

	for _, t := range r.repository.Listar() {
		if t.Tipo == Despesa {
			totalDespesas += t.Valor
		}
	}

	return totalDespesas
}

func (r ResumoFinanceiro) CalcularSaldo() float64 {
	return r.CalcularReceitas() - r.CalcularDespesas()
}

func (r ResumoFinanceiro) CalcularReceitaComprometida() (float64, error) {
	receitas := r.CalcularReceitas()

	if receitas <= 0 {
		return 0, fmt.Errorf("a receita deve ser maior que zero")
	}

	return r.CalcularDespesas() / receitas * 100, nil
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

	for _, t := range r.repository.Listar() {
		if t.Tipo == Despesa {
			categorias[t.Categoria] += t.Valor
		}
	}

	return categorias
}

func (r ResumoFinanceiro) ExibirResumo() error {
	fmt.Println("=== Ninho - Resumo financeiro ===\n")
	fmt.Printf("Total de transações: %d\n", len(r.repository.Listar()))

	fmt.Printf("Receita: %.2f\n", r.CalcularReceitas())
	fmt.Printf("Despesa: %.2f\n", r.CalcularDespesas())
	fmt.Printf("Saldo: %.2f\n", r.CalcularSaldo())
	receitaComprometida, err := r.CalcularReceitaComprometida()
	if err != nil {
		return err
	}
	fmt.Printf("Receita Comprometida: %.2f%%\n", receitaComprometida)
	fmt.Printf("Status Financeiro: %s\n\n", r.ObterStatusFinanceiro())

	despesasPorCategoria := r.ObterDespesasPorCategoria()
	if len(despesasPorCategoria) > 0 {
		fmt.Println("=== Despesas por categoria ===\n")
		for categoria, valor := range despesasPorCategoria {
			fmt.Printf("- %s: %.2f\n", categoria, valor)
		}
	} else {
		fmt.Println("Nenhuma despesa registrada.")
	}

	return nil
}

func main() {
	repository := &MemoryRepository{}

	resumo := NewResumoFinanceiro(repository)

	transacoes := []Transacao{
		{Descricao: "Salário", Valor: 5000, Tipo: Receita, Categoria: "Trabalho"},
		{Descricao: "Freelance", Valor: 500, Tipo: Receita, Categoria: "Trabalho"},
		{Descricao: "Aluguel", Valor: 1680, Tipo: Despesa, Categoria: "Trabalho"},
		{Descricao: "Supermercado", Valor: 600, Tipo: Despesa, Categoria: "Alimentação"},
		{Descricao: "Padaria", Valor: 150, Tipo: Despesa, Categoria: "Alimentação"},
		{Descricao: "Combustível", Valor: 400, Tipo: Despesa, Categoria: "Transporte"},
		{Descricao: "Internet", Valor: 120, Tipo: Despesa, Categoria: "Moradia"},
	}

	for _, t := range transacoes {
		if err := resumo.AdicionarTransacao(t); err != nil {
			fmt.Println(err)
			return
		}
	}

	if err := resumo.ExibirResumo(); err != nil {
		fmt.Println(err)
		return
	}
}
