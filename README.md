

# GL charge API
A simple api service to reserve charging stations

## Installing / Getting started
To get started you need to have docker installed and running.

Then create a `.env` config file in the root of the project. 
Example:

    PORT=8080
    DB_NAME=my_db
    DB_USER=root
    DB_PASSWORD=secret
    DB_URI=mongodb://root:secret@localhost:27017/my_db

Then using docker-compose start the app service.
```shell
  docker-compose up -d app
```

## Developing
- For development, you will also need [golang](https://golang.org/)
- Install packages `$go mod download`
- Run `$go run main.go`


- Run `$go test` to run the tests

