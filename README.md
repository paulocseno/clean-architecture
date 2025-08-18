# Clean Architecture Order System

## Subindo os serviços

```sh
sudo docker-compose up -d --build
```

## Instale o cli de golang-migrate

Siga a documentação do link: 
[golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)

## Rodando as migrations

```sh
migrate -path sql/migrations -database "mysql://root:root@tcp(localhost:3306)/orders" up
```

## Testando REST

Use o arquivo [api/api.http](api/api.http) para testar os endpoints REST.

## Serviços e Portas

- **MySQL:** localhost:3306
- **REST:** http://localhost:8000/
- **gRPC:** localhost:50051
- **GraphQL Playground:** http://localhost:8080/
- **RabbitMQ:** http://localhost:15672/

