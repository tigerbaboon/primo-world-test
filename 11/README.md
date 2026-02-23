# 11. Please provide accesible repo of Golang project that serve below requirements

## Insert database
``` migration_products.sql ```

## Change connection database
``` .env ```

## Start service

```bash

cd 11

# run with make
make api

# or
run ./cmd/api

```

## Api Doc

- Doc Swagger
    - **URL** `/api-docs`

- Product
    - **POST** `/product`
        - Create.
    
    - **PATCH** `/product/:id`
        - Update.
