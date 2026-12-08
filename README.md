# Peipivo MCP Server

MCP-сервер отдаёт боту поддержки факты об аккаунте Peipivo: баланс, операции, записи подписок, обращения, рефералов и подарки. Данные он читает из служебного API бэкенда [peipivobot](https://github.com/mitetenov/peipivobot-backend) (`/internal/support`) по Telegram ID или внутреннему `user_id`.

Сервер **только читает данные**. Через него нельзя менять баланс, создавать или продлевать подписки, оформлять возвраты и выполнять другие действия от имени пользователя.

## Переход с bedolaga-mcp (2.0.0)

Версия 2.0.0 заменяет bedolaga-mcp. Сервер больше не обращается к Web API Bedolaga.

| Было | Стало |
|---|---|
| Образ `mitetenov/bedolaga-mcp` | `mitetenov/peipivo-mcp` |
| `BEDOLAGA_API_URL`, `BEDOLAGA_API_KEY`, `BEDOLAGA_TIMEOUT_MS` | `PEIPIVO_SUPPORT_API_URL`, `PEIPIVO_SUPPORT_API_KEY`, `PEIPIVO_TIMEOUT_MS` |
| Инструменты `bedolaga_*` | Инструменты `peipivo_*` с тем же контрактом идентичности |
| `bedolaga_promocode_check` | Удалён: в Peipivo нет промокодов |
| `bedolaga_gifts_get` (только операции оплаты подарков) | `peipivo_gifts_get` со статусом активации подарка |
| `bedolaga_referrals_get` с процентом комиссии | `peipivo_referrals_get` с фиксированной наградой за первый оплаченный период приглашённого |

## Инструменты

Сервер предоставляет семь инструментов.

### Контракт идентичности

Каждый инструмент принимает **ровно одно** из полей:

- `telegram_id` — положительный Telegram ID пользователя;
- `user_id` — положительный внутренний ID аккаунта Peipivo, если у аккаунта нет Telegram.

Если не передано ни одного поля или переданы оба, инструмент возвращает `invalid_input`. Идентичность не берётся из запроса модели: supportBot всегда подставляет фактического отправителя.

| Инструмент | Что возвращает |
|---|---|
| `peipivo_user_get` | Статус аккаунта, баланс, признаки первого пополнения и оплаченной подписки, реферальный код, был ли пользователь приглашён |
| `peipivo_billing_get` | Баланс, последние операции, последнее завершённое пополнение и покупку, была ли покупка после последнего пополнения, записи подписок |
| `peipivo_payment_status_get` | Операции пополнения, покупки, подарков и возвратов со статусом учёта `completed` / `not_completed` / `unknown` |
| `peipivo_subscription_get` | Записи подписок: тариф, даты, пробный период, автопродление, статус записи |
| `peipivo_tickets_get` | Обращения в поддержку без текста сообщений |
| `peipivo_referrals_get` | Число приглашённых и оплативших, начисления за всё время и за месяц, текущая награда за первый оплаченный период, последние начисления |
| `peipivo_gifts_get` | Купленные подарки: тариф, срок, цена и статус `paid`, `pending_activation` или `delivered`. Ссылки на подарок не возвращаются |

`deposit` означает зачисление на баланс, а не покупку. Покупку подтверждает только завершённая `subscription_payment`. Записи подписок в Peipivo не равны состоянию VPN-панели: фактическое состояние проверяется через отдельный [mcp-remnawave](https://github.com/mitetenov/mcp-remnawave).

## Как боту использовать данные

| Сценарий | Что видно | Действие |
|---|---|---|
| Пополнение без покупки | Есть `deposit`, `purchased_after_latest_deposit: false` | Объяснить, что деньги на балансе, и предложить оформить подписку с баланса |
| Покупка, панель работает | Есть завершённая `subscription_payment` | Проверить панель через Remnawave MCP |
| Покупка без записи в панели | Есть завершённая `subscription_payment` | Передать оператору с кратким описанием расхождения |
| Нет пополнения | `deposit` нет | Не утверждать, что платёжная система не списала деньги; передать оператору, если пользователь сообщает о списании |
| Рефералы, подарки | `peipivo_referrals_get`, `peipivo_gifts_get` | Отвечать по данным Peipivo MCP |
| Ноды, устройства | — | Только Remnawave MCP |

## Формат результата

Каждый инструмент возвращает JSON в текстовом MCP content:

- успех: `ok: true`, `source: "peipivo-mcp"`, `tool`, `data`, `meta`;
- ошибка: `ok: false`, `source`, `tool`, `error.code`, безопасный `error.message`, `error.retryable`.

Тело ответа бэкенда и внутренние ошибки не возвращаются. Инструменты не отдают email, ссылки подписки и подарков, ключи, внешние платёжные ID и персональные данные приглашённых.

### Коды ошибок

| Код | Повтор | Когда возникает |
|---|---|---|
| `invalid_input` | нет | Переданы оба или ни одного поля идентичности, недопустимое значение |
| `not_configured` | нет | Нет или неверна конфигурация окружения |
| `identity_unavailable` | нет | Идентичность нельзя сопоставить с аккаунтом Peipivo |
| `user_not_found` | нет | Аккаунт не найден (404 при поиске аккаунта) |
| `unauthorized` | нет | Неверный ключ API (401/403) |
| `rate_limited` | да | Ограничение частоты (429) |
| `upstream_timeout` | да | Таймаут или сбой сети |
| `upstream_unavailable` | да | Бэкенд недоступен: 5xx, сбой запроса или 404 зависимого ресурса |
| `invalid_upstream_response` | нет | Ответ не JSON или неожиданной формы |
| `internal_error` | нет | Непредвиденная внутренняя ошибка |

## Транспорты

| Транспорт | Запуск | Порт | Протокол |
|---|---|---|---|
| **Streamable HTTP** (основной) | `peipivo-mcp http` | 3100 по умолчанию | MCP на `/`, `GET /health`, `DELETE /` для legacy-сессий |
| Stdio | `peipivo-mcp stdio` | — | MCP stdio |

Эндпоинт `/` обслуживает две эры протокола. Современный протокол `2026-07-28` работает без сессий. Клиенты с initialize-handshake (до `2025-11-25`) получают `Mcp-Session-Id` и передают его в следующих запросах. `GET /health` отдаёт liveness и версию без конфигурации и секретов.

## Переменные окружения

| Переменная | Обязательна | Назначение |
|---|---|---|
| `PEIPIVO_SUPPORT_API_URL` | да | Адрес служебного API бэкенда вместе с `/internal/support`, например `http://peipivo-bot:8080/internal/support` |
| `PEIPIVO_SUPPORT_API_KEY` | да | Значение `SUPPORT_BOT_API_KEY` бэкенда |
| `PEIPIVO_TIMEOUT_MS` | нет | Таймаут запроса к бэкенду, по умолчанию 10000 |
| `MCP_HTTP_HOST`, `MCP_HTTP_PORT` | нет в режиме `http` | Адрес прослушивания, по умолчанию `0.0.0.0:3100` |

## Быстрый старт

```bash
cp .env.example .env
go build -o peipivo-mcp ./cmd/peipivo-mcp
PEIPIVO_SUPPORT_API_URL=http://localhost:8080/internal/support \
PEIPIVO_SUPPORT_API_KEY=your-key \
./peipivo-mcp http
```

Через Docker:

```bash
docker compose up -d
```

Образ запускает Streamable HTTP на порту 3100. В supportBot сервер подключается как `PEIPIVO_MCP_URL=http://peipivo-mcp:3100`.

## Маршруты бэкенда

| Инструмент | Запросы |
|---|---|
| поиск аккаунта | `GET /telegram-accounts/{telegram_id}` или `GET /accounts/{user_id}` |
| `peipivo_billing_get` | `GET /accounts/{id}/transactions` (все, `deposit`, `subscription_payment`) |
| `peipivo_payment_status_get` | `GET /accounts/{id}/transactions` по типам операций |
| `peipivo_subscription_get` | `GET /accounts/{id}/subscriptions` |
| `peipivo_tickets_get` | `GET /accounts/{id}/tickets` |
| `peipivo_referrals_get` | `GET /accounts/{id}/referrals`, `GET /accounts/{id}/transactions?type=referral_reward` |
| `peipivo_gifts_get` | `GET /accounts/{id}/gifts` |

Все запросы — `GET` с заголовком `X-API-Key`.

## Проверка

```bash
gofmt -l cmd internal
go vet ./...
go test ./...
```
