package contas

import "go-oop/clientes"

type ContaPoupanca struct {
	Titular                              clientes.Titular
	NumeroAgencia, NumeroConta, Operacao int
	saldo                                float64
}

func (conta *ContaPoupanca) Sacar(valorSaque float64) string {
	podeSacar := valorSaque > 0 && valorSaque <= conta.saldo
	if podeSacar {
		conta.saldo -= valorSaque
		return "Saque realizado com sucesso"
	} else {
		return "saldo insuficiente"
	}
}

func (conta *ContaPoupanca) Depositar(valorDeposito float64) (string, float64) {
	if valorDeposito > 0 {
		conta.saldo += valorDeposito
		return "Deposito realizado com sucesso", conta.saldo
	}

	return "Não foi possível realizar o depósito", conta.saldo
}

func (conta *ContaPoupanca) Transferir(valorTransferencia float64, contaDestino *ContaPoupanca) bool {
	if valorTransferencia < conta.saldo && valorTransferencia > 0 {
		conta.saldo -= valorTransferencia
		contaDestino.Depositar(valorTransferencia)
		return true
	}
	return false
}

func (conta *ContaPoupanca) Saldo() float64 {
	return conta.saldo
}
