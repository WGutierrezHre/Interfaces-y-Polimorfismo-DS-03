## Interfaces implícitas en Go

En Go, esto significa que un tipo no necesita declarar explícitamente que implementa una interfaz. Simplemente debe definir los métodos que la interfaz requiere.

por ejemplo: 
```go
type AlertSender interface {
	Send(message string) error
}
```

Esta interfaz define que:

- Cualquier tipo que tenga ```go Send(string) error``` puede ser usado como AlertSender
