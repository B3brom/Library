# Library Management System Backend

## Описание

Бэкенд для системы учета книг библиотеки. Приложение предоставляет REST API для управления каталогом книг, пользователями и их выданными книгами.

---

## Запуск приложения

### Вариант 1: Через Go

```bash
go mod tidy
go run cmd\main.go
```

*Откройте 2 командную строку в этой же директории для работы в ней*

### Вариант 2: Скомпилированный exe

```bash
library.exe
```

*Откройте командную строку в этой же директории для работы в ней*

**Требования для работы:**
- `.env` файл с переменными окружения
- Миграции базы данных

---

## Аутентификация

### Получение токена администратора

```bash
curl.exe -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"admin@mail.com\",\"password\":\"admin\"}"
```

**Ответ:** JWT токен

### Сохранение токена в переменную

```bash
set TOKEN=<your_jwt_token_here>
```

Используйте `%TOKEN%` в последующих запросах для авторизации.

---

## API Endpoints

### Управление пользователями

#### Регистрация нового читателя

*Доступ: Администратор*

```bash
curl.exe -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Serega Pirat\",\"email\":\"jane@mail.com\",\"password\":\"zxc\"}"
```

---

### Управление книгами

#### Добавление новой книги

*Доступ: админ*

```bash
curl.exe -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer %TOKEN%" \
  -d "{\"title\":\"1984\",\"author\":\"Джордж Оруэлл\",\"isbn\":\"978-0451524935\"}"
```

#### Список всех книг с фильтром по автору

*Доступ: Авторизованные пользователи*

```bash
curl.exe -H "Authorization: Bearer %TOKEN%" \
  "http://localhost:8080/books?limit=10&offset=0&author=Оруэлл"
```

**Параметры:**
- `limit` - количество книг на странице
- `offset` - смещение от начала списка
- `author` - фильтр по имени автора

#### Получение книги по ID

*Доступ: Авторизованные пользователи*

```bash
curl.exe -H "Authorization: Bearer %TOKEN%" \
  "http://localhost:8080/books/1cc9a3b6-2887-4400-b2d8-e97290fe1ece"
```

---

### Выдача и возврат книг

#### Выдача книги читателю

*Доступ: Администратор*

```bash
curl.exe -X POST http://localhost:8080/issues \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer %TOKEN%" \
  -d "{\"book_id\":\"1cc9a3b6-2887-4400-b2d8-e97290fe1ece\",\"user_id\":\"<user_id>\"}"
```

#### Список книг на руках у читателя

*Доступ: Авторизованные пользователи*

```bash
curl.exe -H "Authorization: Bearer %TOKEN%" \
  "http://localhost:8080/users/<user_id>/books"
```

#### Возврат книги

*Доступ: админ*

```bash
curl.exe -X POST http://localhost:8080/returns \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer %TOKEN%" \
  -d "{\"issue_id\":\"<issue_id>\"}"
```

---

## Уровни доступа

| Операция | Доступ |
|----------|--------|
| Вход в систему | Все пользователи |
| Регистрация пользователя | Администратор |
| Добавление книги | Администратор |
| Просмотр книг | Авторизованные пользователи |
| Выдача книги | Администратор |
| Просмотр своих книг | Авторизованные пользователи |
| Возврат книги | Администратор |
