# Collective Shopping Platform

Микросервисная платформа для коллективных покупок на Go. Backend-система с полноценной микросервисной архитектурой.

## Архитектура

- apiGateway - Единая точка входа (REST API)
- authorizationService - Аутентификация и авторизация (JWT)
- groupService - Управление группами
- productService - Каталог товаров и управление продуктами
- notificationService - Система уведомлений

## Технологический стек

- Язык программирования: Go
- Framework: echo
- ORM: gorm
- DB: PostgreSQL, Redis
- Container: Docker, Docker-compose
- брокер сообщений: Kafka

## Запуск
1. Клонирование репозитория: git clone https://github.com/jst-Frenzy/collectiveShopping.git
2. Настройка файла .env по примеру из .env.example
3. Запуск приложения: docker-compose up --build

## Тестирование API
1. Имортируйте коллекцию "collective shopping.postman_collection.json" из папки postman
2. Запустите сервисы: docker-compose up --build
