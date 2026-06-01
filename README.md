# Бэкенд для системы учета книг библиотеки

## Запуск:
    o.mod tidy
    go run cmd\main.go
    Открыть 2 cmd в этой же директории

## ИЛИ:
    library.exe
    Открыть cmd в этой же директории
    (для работы требуется .env,migrations)

Получение токена админа
    curl.exe -X POST http://localhost:8080/auth/login -H "Content-Type: application/json" -d "{\"email\":\"admin@mail.com\",\"password\":\"admin\"}"

Сохраняем токен в переменную чтоб каждый раз не вводить
    set TOKEN=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiYmU5N2Y3OWEtNzBmOS00ZDA2LTkwYmQtYzI1MjZhNmQ5ODE3IiwiZW1haWwiOiJhZG1pbkBtYWlsLmNvbSIsInJvbGUiOiJhZG1pbiIsImV4cCI6MTc4MDQyOTg5NSwiaWF0IjoxNzgwMzQzNDk1fQ.SEZJFfL27gwViTzV1LxgP7izUR4s4fwdwWDqdDbVMJQ

Регистрация нового читателя(доступ для админа)
    curl.exe -X POST http://localhost:8080/users -H "Content-Type: application/json" -d "{\"name\":\"Serega Pirat\",\"email\":\"jane@mail.com\",\"password\":\"zxc\"}"

Добавлние книги(доступ для админа)
    curl.exe -X POST http://localhost:8080/books -H "Content-Type: application/json" -H "Authorization: Bearer %TOKEN%" -d "{\"title\":\"1984\",\"author\":\"Джордж Оруэлл\",\"isbn\":\"978-0451524935\",\"year\":1949}"

Список книг с фильтром по автору(доступ для авторизованных)
    curl.exe -H "Authorization: Bearer %TOKEN%" "http://localhost:8080/books?limit=10&offset=0&author=Оруэлл"

получение книги по ID(доступ для авторизованных)
    curl.exe -H "Authorization: Bearer %TOKEN%" "http://localhost:8080/books/1cc9a3b6-2887-4400-b2d8-e97290fe1ece"

Выдача книги читателю(доступ для админа)
    curl.exe -X POST http://localhost:8080/issues -H "Content-Type: application/json" -H "Authorization: Bearer %TOKEN%" -d "{\"book_id\":\"1cc9a3b6-2887-4400-b2d8-e97290fe1ece\",\"user_id\":\"<user_id>\"}"

Список книг на руках у читателя(доступ для авторизованных)
    curl.exe -H "Authorization: Bearer %TOKEN%" "http://localhost:8080/users/<user_id>/books"

Возврат книги(доступ для админа)
    curl.exe -X POST http://localhost:8080/returns -H "Content-Type: application/json" -H "Authorization: Bearer %TOKEN%" -d "{\"issue_id\":\"<issue_id>\"}"