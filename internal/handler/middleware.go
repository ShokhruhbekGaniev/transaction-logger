package handler

import (
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware логирует каждый HTTP запрос: метод, путь, время выполнения.
//
// Как работает middleware:
// 1. Принимает next — следующий handler в цепочке (наш реальный endpoint)
// 2. Возвращает НОВЫЙ handler, который:
//    a) Запоминает время начала
//    b) Вызывает next.ServeHTTP (реальный endpoint)
//    c) После завершения — логирует метод, путь, время
//
// Цепочка вызовов: запрос → LoggingMiddleware → mux → endpoint → ответ
//
// LoggingMiddleware с большой буквы — экспортируемая функция.
// Это значит main.go из пакета main может вызвать handler.LoggingMiddleware(mux).
func LoggingMiddleware(next http.Handler) http.Handler {
	// http.HandlerFunc — адаптер: превращает обычную функцию в http.Handler.
	// Это работает потому что тип HandlerFunc имеет метод ServeHTTP(w, r),
	// который просто вызывает саму функцию.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Передаём управление следующему handler'у в цепочке
		next.ServeHTTP(w, r)

		// Логируем ПОСЛЕ того как endpoint отработал
		// time.Since(start) — разница между текущим временем и start
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
