#! /bin/bash

docker compose up \
    --abort-on-container-failure \
    --build \
    --remove-orphans