package auth

import "testing"

var key = []byte("secreto")

func TestRoundTrip(t *testing.T) {
	if u, ok := Verify(Sign("ana", key), key); !ok || u != "ana" {
		t.Fatal(u, ok)
	}
}

func TestTampered(t *testing.T) {
	if _, ok := Verify(Sign("ana", key)+"0", key); ok {
		t.Fatal("alterado")
	}
}

func TestMalformed(t *testing.T) {
	if _, ok := Verify("sin-punto", key); ok {
		t.Fatal("malformado")
	}
}
