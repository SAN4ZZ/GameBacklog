# GameBacklog

Личная библиотека игр на Go. Пользователь добавляет игры из каталога, отмечает прогресс, выставляет оценки и получает до пяти рекомендаций. Профиль выбирается по ID без пароля. Проект предназначен для локальной демонстрации.

## Запуск

Включите Docker и выполните из корня проекта (для Colima сначала выполните `colima start`).

```sh
docker compose up --build -d --wait
docker compose ps
```

Откройте [сайт](http://localhost:8080/) или [Swagger UI](http://localhost:8080/docs/). Для остановки выполните `docker compose down`. Данные PostgreSQL сохраняются в томе. Начальные игры загружаются при первом создании базы.

## Как проходит запрос

```text
Браузер или Swagger UI → nginx
  /games     → каталог    → PostgreSQL (catalog)
  /users     → библиотека → PostgreSQL (library)
  /v1/games  → gRPC-Gateway → gRPC-сервер каталога

Библиотека → gRPC → каталог → Redis (кэш похожих игр)
Библиотека → outbox → publisher → Kafka → consumer → projection в каталоге
```

В проекте два Go-сервиса. REST нужен сайту и Swagger для HTTP-запросов. Библиотека вызывает каталог напрямую по gRPC. Kafka передаёт изменения для общей статистики в фоне.

## Что показать в Swagger

Нажимайте **Try it out**, затем **Execute**. Вместо `{id}` подставляйте номер созданного пользователя, вместо `{game}` используйте 1.

| Шаг | Запрос | Что проверить |
|---|---|---|
| 1 | `GET /games/1` и `GET /v1/games/1` | Одна игра через REST и через шлюз gRPC. Формат полей может отличаться. |
| 2 | `POST /users` с `{"name":"Demo"}` | Скопируйте поле `id` из ответа. |
| 3 | `POST /users/{id}/library` с `{"game_id":1}` | Начальный статус `planned`. |
| 4 | `PATCH /users/{id}/library/{game}` с `{"Status":"completed","Hours":20,"Rating":9}` | В `GET /users/{id}/stats` сразу видны 20 часов. |
| 5 | `GET /games/1/stats` | После обработки события изменится общая статистика. Если ответ ещё старый, повторите запрос. |
| 6 | `GET /v1/games/1/similar` и `GET /users/{id}/recommendations?game_id=1` | Сравните общий список с личным. Добавьте одну из рекомендаций в библиотеку и повторите запрос. Она исчезнет из личного списка. |

## Где открыть код

Начинайте с `routes.go`. Найдите там путь из Swagger и перейдите к указанной функции. В обоих сервисах `main.go` запускает процесс, а `repository.go` содержит запросы к PostgreSQL.

| Сервис | Запуск | HTTP-маршруты | SQL |
|---|---|---|---|
| Каталог | [main.go](cmd/catalog/main.go) | [routes.go](internal/catalog/routes.go) | [repository.go](internal/catalog/repository.go) |
| Библиотека | [main.go](cmd/library/main.go) | [routes.go](internal/library/routes.go) | [repository.go](internal/library/repository.go) |

### Добавление игры

1. [addGame](internal/library/entries.go) получает ID пользователя и игры. Библиотека даёт каталогу до трёх секунд на проверку игры.
2. [GetGame](internal/catalog/similar.go) вызывает [gameCard](internal/catalog/repository.go). Эту же функцию использует [getCard](internal/catalog/games.go) для REST.
3. После успешной проверки библиотека открывает транзакцию. [insertEntry и commitWithEvent](internal/library/repository.go) сохраняют запись и событие вместе. При ошибке до фиксации обе записи откатываются.

### Изменение оценки

1. [updateGame](internal/library/entries.go) читает запись с блокировкой `FOR UPDATE`, заменяет переданные поля и проверяет [Entry.Valid](domain/rules.go).
2. [sendNext](internal/publisher/events.go) отправляет событие из `outbox` в тему `library.entry.changed`. Строка удаляется после подтверждения Kafka.
3. [applyEvent](internal/consumer/events.go) обновляет таблицу `projection` только для более новой версии той же пары пользователь–игра. Повтор события не меняет статистику. [gameStatistics](internal/catalog/repository.go) считает среднюю оценку и число прохождений.

### Похожие игры

1. [recommendations](internal/library/recommendations.go) вызывает [FindSimilarGames](internal/catalog/similar.go) по gRPC.
2. Каталог читает игру и версию каталога в PostgreSQL, затем проверяет [Redis](internal/catalog/cache.go). Ключ зависит от версии и ID игры. При изменении игр [триггер](init.sql) повышает версию. Старый кэш истекает через минуту.
3. Если ответа в Redis нет, [Score](domain/rules.go) даёт 3 балла за жанр и 1 за каждый уникальный общий тег. Каталог исключает нулевые результаты и сортирует остальные по убыванию баллов, при равенстве по возрастанию ID.
4. [newGames](internal/library/recommendations.go) пропускает игры из личной библиотеки и берёт до пяти оставшихся.

## REST
|Метод и маршрут|Действие|
|---|---|
|GET /games?q=название|Поиск|
|POST /games|Создать игру|
|GET, PATCH /games/{id}|Карточка, изменение|
|GET /games/{id}/stats|Общая статистика|
|GET, POST /users|Список, создание аккаунта|
|GET /users/{id}|Открыть профиль|
|GET, PUT /users/{id}/avatar|Получить или загрузить аватар|
|GET /users/{id}/library|Коллекция. Параметры status и favorite необязательны|
|POST /users/{id}/library|Добавить по game_id|
|PATCH, DELETE /users/{id}/library/{game}|Изменить или удалить запись|
|GET /users/{id}/stats|Личные итоги|
|GET /users/{id}/recommendations?game_id=1|Аналоги|

## Проверки

Для локальных тестов нужен Go 1.23 или новее. Docker запускать не требуется. [Тесты библиотеки](internal/library/http_test.go) проверяют HTTP с подменой зависимостей. [Тесты отправки событий](internal/publisher/events_test.go) имитируют ответы Kafka.

```sh
go test ./...
go vet ./...
go test -count=1 '-coverpkg=./cmd/...,./domain,./internal/...' '-coverprofile=coverage.out' ./...
go tool cover '-func=coverage.out'
```

Общее покрытие показано в строке `total`. В расчёт входят пакеты из `cmd`, `domain` и `internal`. Сгенерированный код из `api` исключён.

## Контракт gRPC

[game.proto](api/game.proto) описывает методы и сообщения. [Спецификация Swagger](http://localhost:8080/swagger.json) объединяет REST и маршруты шлюза.

Сгенерированные файлы включены в Git. После изменения контракта выполните scripts/generate.sh из окружения с Python 3, protoc, protoc-gen-go v1.36.5, protoc-gen-go-grpc v1.5.1, protoc-gen-grpc-gateway и protoc-gen-openapiv2 v2.25.1.
