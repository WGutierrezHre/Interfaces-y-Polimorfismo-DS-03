package main

import "ejercicio_1/notificaciones"

func main() {
	providers := []notificaciones.AlertSender{
		notificaciones.Email{Address: "juan@ejemplo.com"},
		notificaciones.SMS{SmsNumber: "+591 70111222"},
		notificaciones.Email{Address: "maria@ejemplo.com"},
		notificaciones.SMS{SmsNumber: "+591 70333444"},
	}

	mensaje := " Hola como estas!!!"

	notificaciones.NotifyAll(providers, mensaje)
}
