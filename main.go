package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"
)

// Alfabeto base62 para gerar códigos curtos
const base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// URLStore armazena mapeamento de códigos para URLs
type URLStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

// ShortenRequest representa o JSON de entrada
type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse representa o JSON de saída
type ShortenResponse struct {
	ShortURL string `json:"short_url"`
	Code     string `json:"code"`
}

// ErrorResponse representa mensagens de erro
type ErrorResponse struct {
	Error string `json:"error"`
}

var store = &URLStore{
	urls: make(map[string]string),
}

func main() {
	http.HandleFunc("/shorten", handleShorten)
	http.HandleFunc("/", handleRedirect)

	// Adicionar CORS para permitir requisições do front-end
	handler := enableCORS(http.DefaultServeMux)

	port := ":8080"
	fmt.Printf("🚀 Servidor rodando em http://localhost%s\n", port)
	fmt.Println("📝 POST /shorten - Encurtar URL")
	fmt.Println("🔗 GET /{code} - Redirecionar")
	fmt.Println("🌐 Abra http://localhost:8080 no navegador")

	log.Fatal(http.ListenAndServe(port, handler))
}

// enableCORS adiciona headers CORS para permitir requisições do front-end
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// handleShorten processa POST /shorten
func handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Validar URL
	if !isValidURL(req.URL) {
		sendError(w, "URL inválida. Deve começar com http:// ou https://", http.StatusBadRequest)
		return
	}

	// Gerar código único
	code := generateUniqueCode()

	// Armazenar mapeamento
	store.mu.Lock()
	store.urls[code] = req.URL
	store.mu.Unlock()

	// Construir URL curta
	shortURL := fmt.Sprintf("http://localhost:8080/%s", code)

	// Responder com sucesso
	response := ShortenResponse{
		ShortURL: shortURL,
		Code:     code,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleRedirect processa GET /{code}
func handleRedirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	// Extrair código do path
	code := strings.TrimPrefix(r.URL.Path, "/")

	if code == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<html>
			<body>
				<h1>🔗 Encurtador de URLs</h1>
				<p>Use POST /shorten para encurtar URLs</p>
				<pre>curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://exemplo.com"}'</pre>
			</body>
			</html>
		`)
		return
	}

	// Buscar URL original
	store.mu.RLock()
	originalURL, exists := store.urls[code]
	store.mu.RUnlock()

	if !exists {
		sendError(w, "Código não encontrado", http.StatusNotFound)
		return
	}

	// Redirecionar
	http.Redirect(w, r, originalURL, http.StatusMovedPermanently)
}

// generateUniqueCode gera um código base62 único
func generateUniqueCode() string {
	const codeLength = 6

	for {
		code := generateRandomCode(codeLength)

		store.mu.RLock()
		_, exists := store.urls[code]
		store.mu.RUnlock()

		if !exists {
			return code
		}
	}
}

// generateRandomCode gera string aleatória base62
func generateRandomCode(length int) string {
	result := make([]byte, length)
	max := big.NewInt(int64(len(base62Chars)))

	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			result[i] = base62Chars[i%len(base62Chars)]
			continue
		}
		result[i] = base62Chars[n.Int64()]
	}

	return string(result)
}

// isValidURL valida se URL começa com http:// ou https://
func isValidURL(url string) bool {
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

// sendError envia resposta de erro em JSON
func sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
