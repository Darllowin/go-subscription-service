// Package docs provides the Swagger documentation for the Subscription Service API.
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "Сервис управления подписками",
    "description": "REST API для агрегации данных об онлайн-подписках пользователей",
    "version": "1.0"
  },
  "host": "localhost:8080",
  "basePath": "/",
  "paths": {
    "/api/v1/subscriptions": {
      "post": {
        "tags": ["Подписки"],
        "summary": "Создать новую подписку",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateSubscriptionRequest"
            }
          }
        ],
        "responses": {
          "201": {
            "description": "Подписка создана",
            "schema": {
              "$ref": "#/definitions/Subscription"
            }
          },
          "400": {
            "description": "Ошибка в запросе — невалидные данные",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      },
      "get": {
        "tags": ["Подписки"],
        "summary": "Получить список подписок",
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "limit",
            "in": "query",
            "type": "integer",
            "description": "Количество записей на странице (по умолчанию 20)"
          },
          {
            "name": "offset",
            "in": "query",
            "type": "integer",
            "description": "Смещение от начала (по умолчанию 0)"
          },
          {
            "name": "user_id",
            "in": "query",
            "type": "string",
            "description": "Фильтр по ID пользователя"
          },
          {
            "name": "service_name",
            "in": "query",
            "type": "string",
            "description": "Фильтр по названию сервиса (поиск по подстроке)"
          }
        ],
        "responses": {
          "200": {
            "description": "Список подписок",
            "schema": {
              "type": "array",
              "items": {
                "$ref": "#/definitions/Subscription"
              }
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      }
    },
    "/api/v1/subscriptions/total-cost": {
      "get": {
        "tags": ["Подписки"],
        "summary": "Рассчитать суммарную стоимость подписок за период",
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "start_month",
            "in": "query",
            "type": "string",
            "required": true,
            "description": "Начало периода (MM-YYYY)"
          },
          {
            "name": "end_month",
            "in": "query",
            "type": "string",
            "required": true,
            "description": "Конец периода (MM-YYYY)"
          },
          {
            "name": "user_id",
            "in": "query",
            "type": "string",
            "description": "Фильтр по ID пользователя"
          },
          {
            "name": "service_name",
            "in": "query",
            "type": "string",
            "description": "Фильтр по названию сервиса"
          }
        ],
        "responses": {
          "200": {
            "description": "Результат расчёта",
            "schema": {
              "$ref": "#/definitions/TotalCostResponse"
            }
          },
          "400": {
            "description": "Ошибка в запросе — неверный формат даты или период",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      }
    },
    "/api/v1/subscriptions/{id}": {
      "get": {
        "tags": ["Подписки"],
        "summary": "Получить подписку по ID",
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "type": "string",
            "required": true,
            "description": "UUID подписки"
          }
        ],
        "responses": {
          "200": {
            "description": "Данные подписки",
            "schema": {
              "$ref": "#/definitions/Subscription"
            }
          },
          "404": {
            "description": "Подписка не найдена",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      },
      "put": {
        "tags": ["Подписки"],
        "summary": "Обновить подписку",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "type": "string",
            "required": true,
            "description": "UUID подписки"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/UpdateSubscriptionRequest"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Подписка обновлена",
            "schema": {
              "$ref": "#/definitions/Subscription"
            }
          },
          "400": {
            "description": "Ошибка в запросе — невалидные данные",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "404": {
            "description": "Подписка не найдена",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      },
      "delete": {
        "tags": ["Подписки"],
        "summary": "Удалить подписку",
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "type": "string",
            "required": true,
            "description": "UUID подписки"
          }
        ],
        "responses": {
          "204": {
            "description": "Подписка удалена (нет тела ответа)"
          },
          "404": {
            "description": "Подписка не найдена",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          },
          "500": {
            "description": "Внутренняя ошибка сервера",
            "schema": {
              "$ref": "#/definitions/ErrorResponse"
            }
          }
        }
      }
    }
  },
  "definitions": {
    "Subscription": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "service_name": { "type": "string" },
        "price": { "type": "integer" },
        "user_id": { "type": "string" },
        "start_date": { "type": "string" },
        "end_date": { "type": "string" },
        "created_at": { "type": "string", "format": "date-time" },
        "updated_at": { "type": "string", "format": "date-time" }
      }
    },
    "CreateSubscriptionRequest": {
      "type": "object",
      "required": ["service_name", "price", "user_id", "start_date"],
      "properties": {
        "service_name": { "type": "string", "example": "Яндекс Плюс" },
        "price": { "type": "integer", "example": 400 },
        "user_id": { "type": "string", "example": "60601fee-2bf1-4721-ae6f-7636e79a0cba" },
        "start_date": { "type": "string", "example": "07-2025" },
        "end_date": { "type": "string", "example": "07-2026" }
      }
    },
    "UpdateSubscriptionRequest": {
      "type": "object",
      "properties": {
        "service_name": { "type": "string" },
        "price": { "type": "integer" },
        "start_date": { "type": "string" },
        "end_date": { "type": "string" }
      }
    },
    "TotalCostResponse": {
      "type": "object",
      "properties": {
        "total_cost": { "type": "integer" },
        "subscriptions_used": { "type": "integer" }
      }
    },
    "ErrorResponse": {
      "type": "object",
      "properties": {
        "error": { "type": "string" }
      }
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Schemes:          []string{},
	Title:            "Сервис управления подписками",
	Description:      "REST API для агрегации данных об онлайн-подписках пользователей",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
