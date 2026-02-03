package main

import ( //pacotes necessários
	"bytes" //para criar buffer do json
	"encoding/json"  //aqui eu converto json para structs do Go
	"fmt" //usado para imprimir mensagens no terminal
	"net/http" //permite criar servidor web, rotas e receber requisições
	"os"
	"strconv"
	"io"
	"github.com/joho/godotenv"
)


//parte das structs

type Payer struct{
	Name string `json:"name"`
	CPF string `json:"cpf_cnpj"`
    Email string `json:"email"`
	Phone string `json:"phone"`	

}

type Item struct {
	Name 	string `json:"name"`
	Description string `json:"description"`
	Quantity int `json:"quantity"`
	UnitPrice int `json:"unit_price"`
}


type CreditCard struct {
	Token       string `json:"token"`
	Installment int    `json:"installment"`
	Eci         string `json:"eci"`
	Cavv        string `json:"cavv"`
	Xid         string `json:"xid"`
	Version     string `json:"version"`
	ReferenceID string `json:"referenceid"`
}


type InvoiceAPI struct{
	Method           string    `json:"method"`
	ProductFisical  string     `json:"product_fisical"`
	IPPayer        string    `json:"ip_payer"`
	TotalPriceCents  int     `json:"total_price_cents"`
	PostbackURL     string   `json:"postback_url"`
	Payer          Payer     `json:"payer"`
	Items         []Item   `json:"items"`
	Card      *CreditCard `json:"card,omitempty"`
}



// Estrutura que vai receber o JSON do front
type InvoiceRequest struct {
	Amount    string `json:"amount"`  //é o valor enviado pelo front
	Description string `json:"description"` //é a descrição enviada pelo front
	Email      string `json:"email"`
	CPF         string `json:"cpf"`
	Phone       string `json:"phone"` 
	Method      string `json:"method"`

	// Dados do cartão (só vem se for cartão)
	CardToken string `json:"cardToken"`
	CardHolder  string `json:"cardHolder"`
	Eci     string `json:"eci"`
	Cavv    string `json:"cavv"`
	Xid      string `json:"xid"`
	Version   string `json:"version"`

}


func getConfig(w http.ResponseWriter, r *http.Request) {
	// Permitir CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Responder pré-flight
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Pegar a chave pública do .env
	publicKey := os.Getenv("SCALEFY_PUBLIC_KEY")
	
	if publicKey == "" {
		http.Error(w, "Chave pública não configurada", http.StatusInternalServerError)
		return
	}

	// Retornar a chave pública pro front
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"publicKey": publicKey,
	})
}


//função principal
func main() {   //Quando alguém (o JS) fizer uma requisição para /invoice, o Go vai chamar a função criarInvoice.
	
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Erro ao carregar .env")
	}
	
	
	http.HandleFunc("/config", getConfig) // rota /config
	http.HandleFunc("/invoice", criarInvoice) // rota /invoice

	fmt.Println("Servidor rodando em http://localhost:8080")  //vai imprimir no terminal que o server subiu
	err = http.ListenAndServe(":8080", nil) //aqui eu inicializo ele na porta 8080
	if err != nil { //se o err é diferente de Nil (que indica as rotas padrão definidas pelo handlefunc)
		fmt.Println("Erro ao iniciar servidor:", err) // caso ocorra algum erro, ele imprime isso no terminal
	}
}

// Função que recebe a requisição do JS
func criarInvoice(w http.ResponseWriter, r *http.Request) {

	// Permitir CORS para desenvolvimento
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	// Responder pré-flight, 
	//É uma verificação de segurança que o navegador faz ANTES de enviar a requisição real!
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost { //aqui eu garanto que só aceito método POST
		//tudo que eu escrevo nele vai para o front
		//r é a requisição que chega do navegador ou do js
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}



	// Ler o body
	var invoice InvoiceRequest //eu estou criando uma variável para armazenar dados 
	err := json.NewDecoder(r.Body).Decode(&invoice) //aqui vou ler o json da requisição feita pelo front e vou preencher a struct invoicerequest
	if err != nil { //se err é diferente ele vai dar erro e imprimir isso
		http.Error(w, "Erro ao ler JSON", http.StatusBadRequest)
		return  //aqui é o ponto que eu conecto o front com o back. O js manda json, o go transforma em struct para eu manipular
	}


	fmt.Println("Dados recebidos:", invoice)

	
	//converter o amount para inteiro (cents)
	//agora aceita valores decimais tipo "10.50" e converte para centavos (1050)
	amountFloat, convErr := strconv.ParseFloat(invoice.Amount, 64)
	if convErr != nil {
		http.Error(w, "Valor inválido para amount", http.StatusBadRequest)
		return
	}
	amountCents := int(amountFloat * 100) //multiplica por 100 para converter para centavos


	// Aqui eu crio a variável invoiceToAPI, que segue o modelo da struct InvoiceAPI
	// Ela representa o payload que será enviado para a API da Scalefy
	//Payload é o corpo da requisição, onde vão os dados importantes.

	invoiceToAPI := InvoiceAPI {
		Method: invoice.Method,
		ProductFisical: "digital",  //ou digital
		IPPayer: 	"127.0.0.1",
		TotalPriceCents: amountCents,
		PostbackURL: "https://seusite.com/webhook",
		Payer: Payer{
			Name: invoice.CardHolder,
			CPF: invoice.CPF,
			Email: invoice.Email,
			Phone: invoice.Phone,
		},
		Items: []Item{
			{
				Name: 	invoice.Description,
				Description: invoice.Description,
				Quantity: 1,
				UnitPrice:   amountCents,
			},
		},
	}

	//caso o método de pagamento for crédito
	if invoice.Method == "credit_card" {
		invoiceToAPI.Card = &CreditCard{
			Token:       invoice.CardToken,  
			Installment: 1,  //pagamento a vista
			Eci:         invoice.Eci,        
			Cavv:        invoice.Cavv,       
			Xid:         invoice.Xid,        
			Version:     invoice.Version,    
			ReferenceID: "REF-123",  //identificador interno da transação
		}
	}

	//json.Marshal transforma structs Go em JSON
	//eu transformei minha struct em bytes, no caso o comando json.marshal
	jsonBody, err := json.Marshal(invoiceToAPI)
	if err != nil {
		http.Error(w, "Erro ao converter para Json", http.StatusInternalServerError)
		return
	}

	//eu crio a variável req e ela vai guardar a requisição http. (ele vem do pacote encoding/json)
	//NewRequest vem do pacote net/http
	//NewBuffer transforma jsonbody em algo que http possa ler como body	
	req, err := http.NewRequest(
		"POST",
		"https://api.scalefypay.com/api/v2/invoices",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		http.Error(w, "Erro ao criar requisição", http.StatusInternalServerError)
		return
	}

	//eu crio a variável privatekey e pego a chave que salvei no sistema
	privateKey := os.Getenv("SCALEFY_PRIVATE_KEY")

if privateKey == "" {
	http.Error(w, "Chave privada não configurada", http.StatusInternalServerError)
	return
}

	//set cria o header se não existir ou sobrescreve se existir 
	//header são metadados, ou seja info sobre a requisição, não o conteúdo em si
	req.Header.Set("Content-Type", "application/json") //indica que o corpo dessa requisição está em json
	req.Header.Set("Authorization", "Bearer "+privateKey)
	// o authorization é o nome do header, padrão do http
	//bearer é o valor do header
	// sua api key é a chave de autenticação
	//sem essa parte a API nem responde

	client := &http.Client{}   //eu crio o cliente http, ele quem envia as requisições http

	//resp é a minha resposta da api
	resp, err := client.Do(req)  //.Do vem do pacote net/http ele executa uma requisição http
	if err != nil{
		http.Error(w, "Erro ao enviar requisição", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	//defer faz com que isso seja executado no final da função, mesmo se der erro ou certo
	//no caso ele fecha o conteúdo que a api respondeu (resp.body)

	//ler o body da resposta da API externa
	bodyBytes, _ := io.ReadAll(resp.Body)

	/*decode transforma em dados Go e tudo isso é salvo no &apiresponse (Eu pego o 
	endereço de memória usando &)*/
	
	//como já lemos o body acima, precisamos recriar ele
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	//nopcloser serve como um enganador para o Go, pois ele exige que o resp.body seja um io.readcloser

	var apiResponse map[string]interface{}
	decodeErr := json.NewDecoder(resp.Body).Decode(&apiResponse)
	if decodeErr != nil {
		//se não conseguir decodificar, envia o texto bruto para o front
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Resposta inválida da API",
			"raw_response": string(bodyBytes),
			"status": resp.StatusCode,
		})
		return
	}

	/*string seriam as chaves que é o id status... 
	a interface diz que pode ser qualquer coisa, numero, texto...
	e o map é a organização desses dois, ele junta esses dois a chave e o valor*/

	/*Cria uma variável chamada apiResponse que vai guardar dados organizados em chave → valor, 
	onde as chaves são string e os valores podem ser qualquer coisa, assim ela recebe 
	os dados da resp.body*/

	//aqui eu respondo o front

	/*para avisar que o conteúdo da resposta é do tipo JSON. 
	O header apenas descreve o tipo de dado, ele não envia o conteúdo.*/
	w.Header().Set("Content-Type", "application/json") 

	//se a API externa retornar status != 200, adiciona erro no front
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": apiResponse,
			"status": resp.StatusCode,
		})
		return
	}

	json.NewEncoder(w).Encode(apiResponse)
	/*e aqui eu converto 
	a variável apiResponse em JSON e escrevo esse JSON no w, que é o corpo da
	resposta HTTP. Tudo que é escrito no w é enviado para o front-end*/

	fmt.Println("Requisição recebida em /invoice")
}