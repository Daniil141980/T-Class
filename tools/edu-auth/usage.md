# EDU Auth на Go

CLI для входа в `edu.tbank.ru` по логину и паролю. Контракт API описан в
[openapi.yaml](openapi.yaml), типы и HTTP-клиент генерирует `oapi-codegen`.
Это описание наблюдаемых запросов, составленное по HAR и проверенному входу;
официальной спецификации внутреннего API нет.

## Сборка и запуск

Нужна версия Go из `go.mod` или новее. Python не нужен.
Команды ниже выполняются из `tools/edu-auth/` относительно корня репозитория.

```sh
go build -o edu-auth ./cmd/edu-auth
./edu-auth profile --har /path/to/course.har
./edu-auth login --login YOUR_LOGIN
```

Пароль вводится скрыто. Для автоматизации доступны `EDU_LOGIN` и `EDU_PASSWORD`.
Аргумента с паролем нет. CLI самостоятельно не читает логин и пароль из HAR.

Файлы по умолчанию:

- `~/.config/tbank-edu-session/client-profile.json` — клиентский профиль.
- `~/.config/tbank-edu-session/session-go.json` — cookies, CSRF и профиль сессии.

CLI записывает файлы атомарно с правами `0600`. Пароль не сохраняется.
Пути меняются через `--profile`, `--output` и `--session` у соответствующих команд.

## Клиентские заголовки

Команда `profile` сохраняет из HAR User-Agent, Client Hints, язык, `priority`,
`x-client-id`, `x-app-version`, `x-embedded`, Referer, feature flags и метаданные visitor.
Cookies, CSRF, OAuth-коды и старые ID запросов в профиль не попадают.
При обновлении браузера или приложения импортируй свежий HAR.

При каждом запросе EDU клиент формирует новый `x-request-id` и текущую дату
в `x-request-data`. `x-session-id` создаётся при входе и остаётся постоянным
для сессии. `Origin`, `Sec-Fetch-*` и XSRF соответствуют шагу входа.
HTTP-библиотека управляет Host, Content-Length, сжатием и cookie jar.

Заголовки сохраняют контекст браузера. TLS и HTTP/2 использует стандартный
Go transport: браузерный сетевой отпечаток не эмулируется.

## Вход

1. `authorize` клиента `Edu` с новым OAuth `state`.
2. Страница входа и `get-state` с новой cookie jar.
3. Отправка логина и пароля со свежим `loginStateId` и XSRF.
4. Проверка `state` на callback.
5. Обмен одноразового `wo_code` через `signin/v8` на cookies EDU и CSRF.

Автоматические редиректы выключены. Каждый переход проверяется; сторонние
хосты отклоняются. Cookies учитывают домен, путь, Secure и срок действия.
При повторной загрузке сессии Max-Age не начинает отсчёт заново.

При неверном пароле, MFA или другом интерактивном шаге CLI останавливается.
Продолжение MFA и автоматический refresh в этой версии не реализованы.
При истечении сессии войди заново. Секреты и callback URL в вывод не попадают.

## OpenAPI и кодогенерация

- `openapi.yaml` — OpenAPI 3.0.3; можно открыть в Swagger Editor или Swagger UI.
- `oapi-codegen.yaml` — настройки генерации.
- `internal/api/client.gen.go` — сгенерированные типы и клиенты.
- `internal/auth/` — цепочка входа, заголовки, cookies и сохранение сессии.
- `cmd/edu-auth/` — CLI.

Версия генератора закреплена как Go tool dependency в `go.mod`.
После изменения контракта выполни:

```sh
go generate ./...
go test ./...
go vet ./...
```

Тесты проверяют валидность OpenAPI, цепочку входа, подмену OAuth state,
редиректы на сторонние хосты, MFA, отказ в авторизации, сроки cookies,
права файлов и исключение секретов из клиентского профиля.
