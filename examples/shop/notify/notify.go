// Package notify arma mensajes para el cliente.
package notify

import (
	"fmt"

	"example.com/money"
)

// Message es un mensaje a enviar.
type Message struct {
	To, Subject, Body string
}

// OrderPaid arma el aviso de pago recibido.
func OrderPaid(email string, order int, total money.Amount) Message {
	return Message{
		To:      email,
		Subject: fmt.Sprintf("Recibimos el pago del pedido %d", order),
		Body:    "Total abonado: " + money.Format(total),
	}
}

// Valid dice si el mensaje tiene destinatario y asunto.
func (m Message) Valid() bool { return m.To != "" && m.Subject != "" }
