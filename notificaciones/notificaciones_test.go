package notificaciones

import (
	"fmt"
	"math/rand"
	"testing"
)

// MOCKPROVIDER CON SLICE DE MENSAJES
type MockProvider struct {
	messages []string
}

func (m *MockProvider) Send(message string) error {
	m.messages = append(m.messages, message)
	return nil
}

// GENERADOR DE MENSAJES ALEATORIOS
var (
	poolWords = []string{
		"High CPU",
		"Low Memory",
		"Disk Full",
		"Network Down",
		"Service Crashed",
	}
	poolNodes = []string{
		"Node-001",
		"Node-002",
		"Node-003",
		"Node-004",
		"Node-005",
	}
)

func generadorMensajeAleatorio() string {
	//rand.Seed(time.Now().UnixNano())

	alert := poolWords[rand.Intn(len(poolWords))]
	node := poolNodes[rand.Intn(len(poolNodes))]
	randomID := rand.Intn(9999)

	return fmt.Sprintf("%s on %s - ID: %d", alert, node, randomID)
}

// TEST: VALIDACION DE SUITE
func TestValidacionSuite(t *testing.T) {
	mock1 := &MockProvider{}
	mock2 := &MockProvider{}
	mock3 := &MockProvider{}
	providers := []AlertSender{mock1, mock2, mock3}

	message := generadorMensajeAleatorio()
	t.Logf("  Mensaje generado: %s", message)
	NotifyAll(providers, message)

	mocks := []*MockProvider{mock1, mock2, mock3}
	for i, mock := range mocks {
		if len(mock.messages) != 1 {
			t.Errorf("Mock %d: estaraba 1 mensaje, pero obtuvo: %d", i+1, len(mock.messages))
		}
		if mock.messages[0] != message {
			t.Errorf("Mock %d: esperaba - %s, pero obtuvo - %s", i+1, message, mock.messages[0])
		}
	}
}

// TEST: CASO MENSAJE VACIO
func TestMensajeVacio(t *testing.T) {
	email := Email{Address: "test@ejemplo.com"}
	sms := SMS{SmsNumber: "+591 70123456"}

	emailvacio := email.Send("")
	smsVacio := sms.Send("")
	if emailvacio == nil {
		t.Error(" Email DEBERÍA fallar con mensaje vacio ")
	}
	if smsVacio == nil {
		t.Error(" SMS DEBERÍA fallar con mensaje vacio ")
	}

	t.Logf("Email error: %v", emailvacio)
	t.Logf("SMS error: %v", smsVacio)
}
