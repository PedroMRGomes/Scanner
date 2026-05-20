# HoneyShareScanner

This is the scanner implementation for HoneyShare.

Done in the context of the 2026 University of Évora Internship.

## Docker Database

To start the containerized databases use the following commands:

    docker compose up -d postgres
    docker compose up -d postgres-test

The `postgres` container should be used for development and experimentation. The `postgres-test` should be used to execute tests.

## Building a binary and executing it

It's usefull to have a binary file that can be used to run the program instead of having to `go run cmd/scanner/scanner.go`
To avoid typing this everytime we want to run the program we'll build the binary with:

1. Accessing the /scanner directory of the project with:

    `cd src/cmd/scanner`

2. Once inside the /src directory type: 

    `go build main.go`

3. If all goess well you should now have a binary file named `main` on the /cmd/scanner/ directory

    To execute it simply type `./main` and watch magic happen

## Acessing the PostgreSQL Database through Docker

Sometimes it´s usefull to acess directly the Database so we can view Data on our Schema to do that we:

1. Make sure the container is **up**

2. When the `postgres` container is up, type:

    `docker exec -it scanner-postgres psql scanner_db -U scanner_user`

3. You can now interact with the Database directly
    To quit type `\q`

## Running the scanner command with Docker

We can also execute our command using Docker containers.

1. Inside the Scanner directory we run:

    `docker compose run --rm scanner $ARGUMENTS`

