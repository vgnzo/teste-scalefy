# Teste Scalefy - Sistema de Pagamento
Sistema de pagamento integrado com API Scalefy, suportando PIX e Cartão de Crédito com autenticação 3DS.

## Como executar

1. Execute o backend:
```bash
go run main.go
```

2. Abra o arquivo `index.html` no navegador

3. Escolha o método de pagamento (PIX ou Cartão)

4. Preencha os dados e clique em "Processar Pagamento"

## Estrutura do projeto
- `main.go` - Backend em Go
- `index.html` - Interface do usuário
- `script.js` - Lógica frontend + integração 3DS
- `NOTAS.md` - Anotações técnicas do desenvolvimento

## Tecnologias
- Backend: Go
- Frontend: HTML + JavaScript (ES6 Modules)
- SDK: Carthero (tokenização + 3DS)
- API: Scalefy Payment Gateway