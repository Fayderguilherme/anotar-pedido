package main

import "fmt"

func main() {
	var preco float64

	fmt.Println("Bem-vindo ao MClove")

	for {
		fmt.Println("Faça o seu pedido")
		fmt.Println("1 - Hambúrguer R$ 20,00, 2 - Batata frita R$ 13,00, 3 - Combo R$ 24,90, 4 - Cookies R$ 8,00, 0 - Finalizar")

		var pedido int
		fmt.Scan(&pedido)

		switch pedido {
		case 1:
			preco = calculolanche(preco, 20.00)
			fmt.Println("Hambúrguer adicionado")
		case 2:
			preco = calculolanche(preco, 13.00)
			fmt.Println("Batata frita adicionada")
		case 3:
			preco = calculolanche(preco, 24.90)
			fmt.Println("Combo adicionado")
		case 4:
			preco = calculolanche(preco, 8.00)
			fmt.Println("Cookies adicionados")
		case 0:
			fmt.Printf("O seu pedido ficou em R$ %.2f\n", preco)
			return
		default:
			fmt.Println("Opção inválida")
		}
	}
}

func calculolanche(preco, valor float64) float64 {
	return preco + valor
}
