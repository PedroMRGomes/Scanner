# HoneyShareScanner

This is the scanner implementation for HoneyShare.

Done in the context of the 2026 University of Évora Internship.

## Docker Database

To start the containerized databases use the following commands:

    docker compose up -d postgres
    docker compose up -d postgres-test

The `postgres` container should be used for development and experimentation. The `postgres-test` should be used to execute tests.
