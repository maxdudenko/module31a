package main

import (
	"GoNews/pkg/api"
	"GoNews/pkg/storage"
	"context"
	"log"

	// "GoNews/pkg/storage/memdb"
	// "GoNews/pkg/storage/postgres"
	"GoNews/pkg/storage/mongo"
	"fmt"
	"net/http"
)

// Сервер GoNews.
type server struct {
	db  storage.Interface
	api *api.API
}

func main() {
	// Создаём объект сервера.
	var srv server

	// Создаём объекты баз данных.
	//
	// БД в памяти.
	// db := memdb.New()

	// Реляционная БД PostgreSQL.
	// db2, err := postgres.New("postgres://admin:password123@10.166.100.58:5432/module31a")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer db2.Close()

	// Документная БД MongoDB.
	db3, err := mongo.New("mongodb://localhost:27017/")
	if err != nil {
		log.Fatal(err)
	}
	defer db3.Close(context.Background())

	// Инициализируем хранилище сервера конкретной БД.
	srv.db = db3

	// Создаём объект API и регистрируем обработчики.
	srv.api = api.New(srv.db)

	// Запускаем веб-сервер на порту 8080 на всех интерфейсах.
	// Передаём серверу маршрутизатор запросов,
	// поэтому сервер будет все запросы отправлять на маршрутизатор.
	// Маршрутизатор будет выбирать нужный обработчик.
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", srv.api.Router())
}
