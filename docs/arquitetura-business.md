# Arquitetura das aplicações de negócio

A [decisão 008](decisoes.md) vale para cada aplicação em `backend/business/`. Os BFFs em `backend/entrypoint/` seguem as convenções do GoWrench.

## Estrutura de uma aplicação

Cada aplicação tem um `go.mod` próprio. Quando houver vários módulos, use `go.work` para trabalhar com eles em conjunto. Crie as pastas conforme a necessidade. O domínio de hábitos e o caso de uso de criação abaixo são exemplos.

```text
backend/business/habits/
├── cmd/api/main.go
├── internal/
│   ├── controllers/habit_controller.go
│   ├── consumers/habit_consumer.go
│   ├── usecases/
│   │   └── createhabit/
│   │       ├── request.go
│   │       ├── response.go
│   │       ├── handler.go
│   │       ├── ports.go
│   │       └── handler_test.go
│   ├── domain/
│   │   ├── entities/habit.go
│   │   ├── valueobjects/
│   │   ├── services/
│   │   ├── events/
│   │   └── errors/
│   ├── infra/
│   │   ├── repositories/habit_repository.go
│   │   ├── clients/notification/
│   │   │   ├── client.go
│   │   │   ├── mapper.go
│   │   │   └── dtos/
│   │   ├── messaging/
│   │   ├── cache/
│   │   └── database/
│   ├── config/
│   └── bootstrap/
├── migrations/
├── go.mod
├── Dockerfile
└── README.md
```

Use nomes de pacote curtos, em minúsculas e sem hífens. O pacote identifica a operação, como em `createhabit.Request`, `createhabit.Response` e `createhabit.NewHandler`.

## Dependências e validações

| Componente | Responsabilidade | Limite |
| --- | --- | --- |
| Controllers | Validar o formato HTTP e JSON, chamar o caso de uso e traduzir a resposta | Sem acesso direto à infraestrutura ou aos consumers |
| Consumers | Validar mensagens e acionar casos de uso | Sem acesso direto à infraestrutura ou aos controllers |
| Use cases | Verificar permissões e existência de registros, coordenar o domínio e chamar interfaces locais | Sem importar controllers, consumers ou infraestrutura concreta |
| Domain | Garantir invariantes em entidades e objetos de valor, incluindo unidades de medida | Independente de transporte, persistência e demais camadas |
| Repositories | Persistir e consultar entidades, usando os drivers necessários | Sem dependência de controllers ou consumers |
| Clients | Converter dados internos em DTOs específicos da integração e mapear as respostas | DTOs externos ficam no pacote da integração |
| Bootstrap | Ler configurações via config, construir implementações e injetá-las manualmente nos construtores | Pode importar todas as camadas para conectá-las |

Organize implementações de repositório por agregado. Casos de uso distintos podem compartilhar a implementação e declarar interfaces diferentes. Consultas especializadas podem ter repositórios de leitura próprios. Mantenha restrições de integridade também no banco e versione suas mudanças em `migrations/`.

## Exemplo de um caso de uso

O exemplo reúne os arquivos do pacote `createhabit` em um trecho. Pressupõe um módulo chamado `habits` e um construtor de domínio que valida a entidade e atribui seu identificador.

```go
package createhabit

import (
    "context"

    "habits/internal/domain/entities"
)

// request.go
type Request struct {
    UserID string
    Name   string
}

// response.go
type Response struct {
    ID string
}

// ports.go
type HabitRepository interface {
    Save(ctx context.Context, habit *entities.Habit) error
}

// handler.go
type Handler struct {
    repository HabitRepository
}

func NewHandler(repository HabitRepository) *Handler {
    return &Handler{repository: repository}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
    habit, err := entities.NewHabit(req.UserID, req.Name)
    if err != nil {
        return Response{}, err
    }
    if err := h.repository.Save(ctx, habit); err != nil {
        return Response{}, err
    }
    return Response{ID: habit.ID}, nil
}
```

O bootstrap passa a implementação concreta a `createhabit.NewHandler`. Como o caso de uso só precisa salvar um hábito, a interface expõe apenas `Save`. Tanto um controller quanto um consumer podem chamar o mesmo handler.

## Testes

Mantenha arquivos `*_test.go` junto da implementação. Teste as invariantes no domínio e use implementações em memória das interfaces nos testes do handler. No exemplo, verifique se uma entrada inválida impede a gravação, se uma falha de persistência retorna erro e se uma criação válida devolve o identificador.

Cubra os repositórios e clientes com testes de integração. Verifique o mapeamento das entidades para o banco e a conversão dos DTOs de cada serviço externo.
