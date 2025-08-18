# Clean Architecture Order System

## Subindo o ambiente

```sh
docker-compose up -d
```

## Criando o database

```sh
mysql -u root -p -h 127.0.0.1 -e "CREATE DATABASE IF NOT EXISTS orders;"
```

## Rodando as migrations

```sh
migrate -path sql/migrations -database "mysql://root:root@tcp(localhost:3306)/orders" up
```

## Testando REST

Use o arquivo [api/api.http](api/api.http) para testar os endpoints REST.

## Serviços e Portas

- **MySQL:** localhost:3306
- **REST:** http://localhost:8000
- **gRPC:** localhost:50051
- **GraphQL Playground:** http://localhost:8080

