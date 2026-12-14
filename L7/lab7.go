package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// Выбираем, какую из программ запускать, по первому аргументу.
func main() {
	if len(os.Args) < 2 {
		fmt.Println("использование: go run . <tcpserver|tcpclient|httpserver|wschat>")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "tcpserver":
		runTCPServer()
	case "tcpclient":
		runTCPClient()
	case "httpserver":
		runHTTPServer()
	case "wschat":
		runWSChat()
	default:
		fmt.Println("неизвестный режим:", os.Args[1])
		os.Exit(1)
	}
}

// Задачи 1 и 3: TCP-сервер с горутинами и graceful shutdown
func runTCPServer() {
	// Задача 3: подписываемся на Ctrl+C / SIGTERM для корректной остановки.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Задача 1: начинаем слушать порт.
	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("TCP-сервер слушает :9000")

	var (
		wg    sync.WaitGroup // ждём завершения всех обработчиков
		mu    sync.Mutex
		conns = map[net.Conn]struct{}{} // активные соединения
	)

	// Задача 3: по сигналу закрываем listener, чтобы Accept вернул ошибку.
	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	// Задача 1: цикл приёма входящих соединений.
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break // сервер останавливается штатно
			}
			log.Println("accept:", err)
			continue
		}

		mu.Lock()
		conns[conn] = struct{}{}
		mu.Unlock()

		// Задача 3: каждое соединение обрабатывается в своей горутине.
		wg.Add(1)
		go func() {
			defer wg.Done()
			handleTCPConn(conn)
			mu.Lock()
			delete(conns, conn)
			mu.Unlock()
		}()
	}

	// Задача 3: закрываем активные соединения и дожидаемся горутин.
	log.Println("остановка: закрываем активные соединения...")
	mu.Lock()
	for c := range conns {
		c.Close()
	}
	mu.Unlock()
	wg.Wait()
	log.Println("сервер остановлен")
}

// Задача 1: читаем сообщения клиента, печатаем их и отвечаем подтверждением.
func handleTCPConn(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr()
	log.Println("подключился", addr)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		log.Printf("[%s] %s", addr, scanner.Text())
		if _, err := conn.Write([]byte("OK: сообщение получено\n")); err != nil {
			return
		}
	}
	log.Println("отключился", addr)
}

// Задача 2: TCP-клиент
func runTCPClient() {
	// Подключаемся к серверу.
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close() // Завершаем соединение после получения ответа.

	// Читаем сообщение, введённое пользователем.
	fmt.Print("Введите сообщение: ")
	text, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	// Отправляем сообщение серверу.
	if _, err := fmt.Fprint(conn, text); err != nil {
		log.Fatal(err)
	}

	// Ждём и выводим ответ сервера.
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("Ответ сервера: ", reply)
}

// Задачи 4 и 5: HTTP-сервер с маршрутизацией и middleware

// Задача 4: GET /hello возвращает приветствие.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет! Это HTTP-сервер на Go.")
}

// Задача 4: POST /data принимает JSON и выводит его в консоль.
func dataHandler(w http.ResponseWriter, r *http.Request) {
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "некорректный JSON", http.StatusBadRequest)
		return
	}
	log.Printf("получен JSON: %v", payload)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "данные получены")
}

// Задача 5: дополнительный маршрут для проверки работоспособности.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

// Задача 5: middleware логирует метод, URL и время выполнения запроса.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL, time.Since(start))
	})
}

func runHTTPServer() {
	// Задача 5: регистрируем несколько маршрутов (метод + путь).
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("POST /data", dataHandler)
	mux.HandleFunc("GET /health", healthHandler)

	// Задача 5: оборачиваем весь роутер в middleware и запускаем сервер.
	log.Println("HTTP-сервер слушает :8080")
	log.Fatal(http.ListenAndServe(":8080", logging(mux)))
}

// Задача 6: чат на веб-сокетах
// Превращаем обычный HTTP-запрос в веб-сокет соединение.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Хаб хранит подключённых клиентов и рассылает им сообщения.
type hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]struct{}
}

// Рассылаем сообщение всем клиентам (мьютекс также сериализует записи).
func (h *hub) broadcast(mt int, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if err := c.WriteMessage(mt, msg); err != nil {
			c.Close()
			delete(h.clients, c)
		}
	}
}

// Регистрируем клиента и читаем его сообщения, пока он не отключится.
func (h *hub) serveWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}

	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, conn)
		h.mu.Unlock()
		conn.Close()
	}()

	for {
		mt, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		h.broadcast(mt, msg) // каждое сообщение уходит всем подключённым
	}
}

func runWSChat() {
	h := &hub{clients: map[*websocket.Conn]struct{}{}}

	// Отдаём страницу-клиент и эндпоинт веб-сокета.
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(chatPage))
	})
	mux.HandleFunc("/ws", h.serveWS)

	log.Println("Чат: http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}

// Простой браузерный клиент чата.
const chatPage = `<!doctype html>
<meta charset="utf-8"><title>Чат</title>
<div id="log" style="height:300px;overflow:auto;border:1px solid #888;padding:8px"></div>
<input id="msg" placeholder="Сообщение" style="width:70%">
<button onclick="send()">Отправить</button>
<script>
const log = document.getElementById('log'), input = document.getElementById('msg');
const ws = new WebSocket('ws://' + location.host + '/ws');
ws.onmessage = e => { log.append(e.data, document.createElement('br')); log.scrollTop = log.scrollHeight; };
function send() { if (input.value) { ws.send(input.value); input.value = ''; } }
input.addEventListener('keydown', e => { if (e.key === 'Enter') send(); });
</script>`
