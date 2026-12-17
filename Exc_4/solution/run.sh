#!/bin/sh

# docker build
docker build -t orderservice .

# docker run db
docker volume create order-db-data
docker run -d --name order-db --network host --env-file debug.env -v order-db-data:/var/lib/postgresql/18/docker postgres:18

# wait for the database to start
sleep 10

# docker run orderservice
docker run -d --name orderservice --network host --env-file debug.env orderservice
