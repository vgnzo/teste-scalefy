# Notas do Projeto - Teste Scalefy

Algumas anotações que fiz enquanto desenvolvia o desafio.

---

## Coisas importantes do Go que aprendi

**json.NewEncoder(w)**  
Isso cria um codificador de JSON que manda os dados direto pro `w`, que é a resposta HTTP. Tipo, ele já converte e envia pro front na mesma hora.

**err**  
É tipo uma variável que guarda se deu erro ou não. Sempre que uso uma função que pode dar erro, eu verifico se `err != nil` (se é diferente de nada).

**:= vs =**  
O `:=` cria a variável e já joga o valor nela.  
O `=` só atribui valor numa variável que já existe.

**w e r**  
- `r` é a requisição que chega do navegador (o que o JS mandou)
- `w` é a resposta que eu vou mandar de volta pro front

O fluxo é tipo: Front manda coisa → Go recebe no `r` → processa → manda resposta no `w` → Front recebe de volta

**header()**  
São tipo metadados da requisição. Não é o conteúdo em si, é informação SOBRE o conteúdo. Tipo "isso aqui é JSON", "precisa de autenticação", essas coisas.

---

## JavaScript

**response.json()**  
Pega a resposta que o Go mandou e transforma o JSON em objeto JavaScript.  
Aí dá pra acessar tipo `data.message` ou `data.amount`.

---

## Como funciona o fluxo

**PIX:**
1. Front manda valor, descrição e email
2. Go converte pra centavos (multiplica por 100)
3. Monta o JSON pro jeito que a Scalefy quer
4. Manda pra API
5. Scalefy devolve um QR Code

**Cartão:**
1. Front pega os dados do cartão
2. SDK da Carthero tokeniza (deixa seguro) e faz o 3DS
3. Front manda só o token pro Go (não manda os dados do cartão)
4. Go pega esse token e manda pra Scalefy
5. Scalefy processa e retorna se deu certo

---

## Estrutura dos dados

**InvoiceRequest** - o que vem do front  
**InvoiceAPI** - o que eu mando pra Scalefy  
**CreditCard** - dados do cartão depois de tokenizado  
**Payer** - infos de quem tá pagando  
**Item** - o produto que tá sendo vendido

---

## Segurança

- CORS tá liberado só pra desenvolvimento (em produção tem que ajustar)
- - Chave privada vem de variável de ambiente (.env), não fica versionada no repositório

- Cartão é tokenizado no front, nunca passa os dados reais pro backend
- 3DS faz uma autenticação extra do cartão

---

## Observações

O pré-flight OPTIONS é tipo uma pergunta que o navegador faz antes de mandar a requisição de verdade. Ele pergunta "posso mandar?", o Go responde "pode", aí ele manda.

O `io.NopCloser` é meio que um "enganador" pro Go. Como eu já li o body da resposta (pra ver o que veio), preciso recriar ele. O NopCloser adiciona um `.Close()` fake só pra satisfazer o Go.