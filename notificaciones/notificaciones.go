package notificaciones

import (
	"errors"
	"log"
	"strings"
)

type AlertSender interface {
	Send(message string) error
}

type Email struct {
	Address string
}
type SMS struct {
	SmsNumber string
}

func (e Email) Send(message string) error {
	if strings.TrimSpace(message) == "" {
		return errors.New(" El mensaje no puede ser vacio")
	}
	log.Println("   Email enviado a: ", e.Address)
	log.Println(" Mensaje Email: ", message)
	return nil
}

func (s SMS) Send(message string) error {
	if strings.TrimSpace(message) == "" {
		return errors.New(" El mensaje no puede ser vacio")
	}
	log.Println("   SMS enviado a: ", s.SmsNumber)
	log.Println(" Mensaje SMS: ", message)
	return nil
}

func NotifyAll(providers []AlertSender, message string) {
	for _, prov := range providers {
		err := prov.Send(message)
		if err != nil {
			log.Printf(" %T falló: %v\n", prov, err)
		}

	}
}
