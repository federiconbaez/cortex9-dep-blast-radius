package notify

import (
	"strings"
	"testing"
)

func TestOrderPaidSubject(t *testing.T) {
	m := OrderPaid("ana@example.com", 7, 1250)
	if m.Subject != "Recibimos el pago del pedido 7" || !m.Valid() {
		t.Fatal(m)
	}
}

func TestOrderPaidMentionsTotal(t *testing.T) {
	if m := OrderPaid("ana@example.com", 7, 1250); !strings.HasPrefix(m.Body, "Total abonado: ") {
		t.Fatal(m.Body)
	}
}

func TestInvalidWithoutRecipient(t *testing.T) {
	if (Message{Subject: "x"}).Valid() {
		t.Fatal("sin destinatario")
	}
}
