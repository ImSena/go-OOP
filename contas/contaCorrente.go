package contas

import "go-oop/clientes"

type ContaCorrente struct {
	Titular       clientes.Titular
	NumeroAgencia int
	NumeroConta   int
	//maiuscula o minuscula é visibilidade
	saldo float64
}

func (conta *ContaCorrente) Sacar(valorSaque float64) string {
	podeSacar := valorSaque > 0 && valorSaque <= conta.saldo
	if podeSacar {
		conta.saldo -= valorSaque
		return "Saque realizado com sucesso"
	} else {
		return "saldo insuficiente"
	}
}

func (conta *ContaCorrente) Depositar(valorDeposito float64) (string, float64) {
	if valorDeposito > 0 {
		conta.saldo += valorDeposito
		return "Deposito realizado com sucesso", conta.saldo
	}

	return "Não foi possível realizar o depósito", conta.saldo
}

func (conta *ContaCorrente) Transferir(valorTransferencia float64, contaDestino *ContaCorrente) bool {
	if valorTransferencia < conta.saldo && valorTransferencia > 0 {
		conta.saldo -= valorTransferencia
		contaDestino.Depositar(valorTransferencia)
		return true
	}
	return false
}

func (conta *ContaCorrente) Saldo() float64 {
	return conta.saldo
}
