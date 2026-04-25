package main

import (
	"fmt"
	"go-oop/clientes"
	"go-oop/contas"
	//se eu colocar algo na frente eu posso colocar um alias
)

func main() {

	//se eu quero alguns campos eu posso omitir
	contaBruno := contas.ContaCorrente{
		Titular: clientes.Titular{
			Nome:      "Bruno",
			CPF:       "123",
			Profissao: "Empresário",
		},
		NumeroAgencia: 13,
		NumeroConta:   123456,
	}

	contaBruno.Depositar(10000)

	//se eu popular tudo eu coloco tudo
	//se eu coloco em um package, tenho que inferir o name
	clienteBia := clientes.Titular{
		Nome:      "Bia",
		CPF:       "321",
		Profissao: "Psicologa",
	}

	contaBia := contas.ContaCorrente{
		Titular:       clienteBia,
		NumeroAgencia: 13,
		NumeroConta:   123456,
	}

	contaBia.Depositar(10000)
	PagarBoleto(&contaBia, 500)

	//tenho que passar o endereço da conta que será alterada, pois se não será passado uma cópia
	status := contaBruno.Transferir(500, &contaBia)

	fmt.Println(status)
	fmt.Println(contaBruno)
	fmt.Println(contaBia)

	//Comparation
	//se eu crio cm os mesmos valores e eu comparar, ele compara os valores
	//Mas se eu comparo com uma var que guarda um endereço, famoso ponteiro, da false

	// var contaFulano *ContaCorrente
	// contaFulano = new(ContaCorrente)
	// contaFulano.titular = "Fulano"

	// fmt.Println(contaBruno)
	// fmt.Println(contaBia)
	// fmt.Println(*contaFulano)
}

func PagarBoleto(conta verificarConta, valorBoleto float64) {
	conta.Sacar(valorBoleto)
}

type verificarConta interface {
	Sacar(valor float64) string
}
