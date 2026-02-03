// Importa a função createCh do SDK
import { createCh } from "https://cdn.carthero.com.br/v1/script.min.js";

// cria um objeto configurado pra mim usar
let ch;

// busca a chave pública no backend
async function initCarthero() {
  const response = await fetch("http://localhost:8080/config");
  const data = await response.json();

  ch = createCh()
    .setBackendUrl("https://api.scalefypay.com")
    .setPublicToken(data.publicKey);
}

// inicializa o SDK antes de qualquer pagamento
initCarthero();

// elementos da página
const btnPagar = document.getElementById("btnPagar");
const resultado = document.getElementById("resultado");
const cardFields = document.getElementById("card-fields");
const pixMethod = document.getElementById("pix-method");
const cardMethod = document.getElementById("card-method");

// Quando clicar nos métodos de pagamento
document.getElementById("radio-pix").addEventListener("change", function() {
  if (this.checked) {
    cardFields.classList.add("hidden"); // esconde campos do cartão
    pixMethod.classList.add("active"); //destaca cartão
    cardMethod.classList.remove("active"); //remove o destaque do pix
  }
});

document.getElementById("radio-card").addEventListener("change", function() {
/*quando tiver selecionado uma opção (no caso essa função seria do radio 
button) e eu quiser mudar a minha opção 
ele vai usar o change e assim vai disparar essa função. O evento change detecta 
que eu mudei de opção */

  if (this.checked) {//aqui é caso o radio button estiver marcado 
    cardFields.classList.remove("hidden"); // mostra campos do cartão
    cardMethod.classList.add("active"); //vai adicionar borda verde
    pixMethod.classList.remove("active"); //vai deixa borda cinza 
  }
});

// Função principal de pagamento
btnPagar.addEventListener("click", async () => {

  // Pegar valores digitados no campos
  const amount = document.getElementById("amount").value;
  const description = document.getElementById("description").value;
  const email = document.getElementById("email").value;
  const cpf = document.getElementById("cpf").value;
  const phone = document.getElementById("phone").value;

  // Validação básica, para que se tiver um campo vazio mostro erro e para
  if (!amount || !description || !email || !cpf || !phone) {
    resultado.textContent = "Preencha todos os campos obrigatórios.";
    resultado.className = "error";
    return;
  }

  // Validar se CPF tem 11 dígitos
  if (cpf.length !== 11 || isNaN(cpf)) {
    resultado.textContent = "CPF deve conter exatamente 11 números.";
    resultado.className = "error";
    return;
  }

  // Validar se telefone tem 10 ou 11 dígitos
  if ((phone.length !== 10 && phone.length !== 11) || isNaN(phone)) {
    resultado.textContent = "Telefone deve conter 10 ou 11 números.";
    resultado.className = "error";
    return;
  }

  // Verificar qual método foi selecionado
  const metodoPagamento = document.querySelector('input[name="payment"]:checked').value;

  // Desabilitar botão enquanto processa
  btnPagar.disabled = true;
  btnPagar.textContent = "Processando...";
  resultado.textContent = "";

  try {
    
    if (metodoPagamento === "pix") {
      //  PAGAMENTO PIX 
      await pagarComPix(amount, description, email, cpf, phone);
      
    } else if (metodoPagamento === "credit_card") {
      //  PAGAMENTO CARTÃO 
      await pagarComCartao(amount, description, email, cpf, phone);
    }

  } catch (error) {
    console.error("Erro:", error);
    resultado.textContent = "Erro ao processar pagamento: " + error.message;
    resultado.className = "error";
  } finally {
    // Reabilitar botão
    btnPagar.disabled = false;
    btnPagar.textContent = "Processar Pagamento";
  }
});

//  FUNÇÃO: Pagar com PIX 
async function pagarComPix(amount, description, email, cpf, phone) {
  
  //o fetch vai fazer a requisição http
  const response = await fetch("http://localhost:8080/invoice", {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ //json.strigify tranforma o objeto js em texto json
      amount, 
      description,
      email,
      cpf,
      phone,
      method: "pix"  // indica que é PIX
    })
  });

  if (!response.ok) throw new Error("Erro na requisição");

  const data = await response.json();
  console.log("Resposta PIX:", data);
  
  resultado.textContent = "✅ " + (data.message || "Pagamento PIX criado com sucesso!");
  resultado.className = "success";
}

//  FUNÇÃO: Pagar com Cartão (3DS + Tokenização) 
async function pagarComCartao(amount, description, email, cpf, phone)  {
  
  // Pegar dados do cartão digitados
  const cardNumber = document.getElementById("card-number").value;
  const cardMonth = document.getElementById("card-month").value;
  const cardYear = document.getElementById("card-year").value;
  const cardCvv = document.getElementById("card-cvv").value;
  const cardHolder = document.getElementById("card-holder").value;

  // Validar campos do cartão
  if (!cardNumber || !cardMonth || !cardYear || !cardCvv || !cardHolder) {
    throw new Error("Preencha todos os dados do cartão");
  }

  // Converter amount para centavos
  const amountCents = Math.round(parseFloat(amount) * 100);

  console.log("Iniciando tokenização + 3DS...");

  // ========== TOKENIZAR CARTÃO + 3DS ==========
  const { token, status, eci, cavv, xid, version } = await ch.encrypt(
    {
      number: cardNumber.replace(/\s/g, ''),  // remove espaços
      expMonth: cardMonth,
      expYear: cardYear,
      cvv: cardCvv
    },
    {
      amount: amountCents,
      currency: "BRL",
      orderId: "ORD-" + Date.now(),  // gera ID único
      customer: { 
        email: email,
        name: cardHolder
      }
    }
  );

  console.log("Token recebido:", token);
  console.log("Status 3DS:", status);

  //  ENVIAR TOKEN PRO BACKEND 
  const response = await fetch("http://localhost:8080/invoice", {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({
      amount,
      description,
      email,
      cpf,
      phone,
      method: "credit_card",
      cardToken: token,  // token gerado pelo 3DS
      cardHolder: cardHolder,
      // Dados 3DS
      cavv: cavv,
      xid: xid,
      eci: eci,
      version: version
    })
  });

  if (!response.ok) throw new Error("Erro ao processar cartão");

  const data = await response.json();
  console.log("Resposta Cartão:", data);

  resultado.textContent = "✅ " + (data.message || "Pagamento com cartão aprovado!");
  resultado.className = "success";
}
