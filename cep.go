package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Estrutura genérica para armazenar a resposta (ambas APIs têm campos parecidos)
type Endereco struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
	ApiOrigem  string `json:"-"` // não vem do JSON, será preenchido manualmente
}

// Faz requisição HTTP e retorna o endereço ou erro
func buscaCEP(ctx context.Context, url string, origem string, ch chan<- Endereco) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var end Endereco
	if err := json.Unmarshal(body, &end); err != nil {
		return
	}

	end.ApiOrigem = origem
	ch <- end
}

func main() {
	var cep string
	fmt.Print("Digite o CEP (apenas números): ")
	fmt.Scan(&cep)

	// Channel para receber as respostas
	result := make(chan Endereco, 2)

	// Contexto com timeout de 1 segundo
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// URLs das APIs
	api1 := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	api2 := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)

	// Executa ambas as chamadas simultaneamente
	go buscaCEP(ctx, api1, "BrasilAPI", result)
	go buscaCEP(ctx, api2, "ViaCEP", result)

	select {
	case res := <-result:
		fmt.Println("✅ Resposta recebida da API:", res.ApiOrigem)
		fmt.Println("------------------------------------")
		fmt.Printf("CEP: %s\n", res.Cep)
		fmt.Printf("Logradouro: %s\n", res.Logradouro)
		fmt.Printf("Bairro: %s\n", res.Bairro)
		fmt.Printf("Cidade: %s\n", res.Localidade)
		fmt.Printf("Estado: %s\n", res.Uf)
	case <-ctx.Done():
		fmt.Println("❌ Erro: Timeout de 1 segundo atingido. Nenhuma API respondeu a tempo.")
	}
}
