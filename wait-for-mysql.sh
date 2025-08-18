#!/bin/sh
# Aguarda o MySQL aceitar conexões na porta 3306

echo "Aguardando MySQL ficar disponível..."
while ! nc -z mysql 3306; do
  sleep 1
done
echo "MySQL está disponível!"
exec "$@"