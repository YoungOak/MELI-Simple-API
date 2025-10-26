#! /bin/bash

trap "rm ./meli-simple-api" INT TERM 

go build . && ./meli-simple-api